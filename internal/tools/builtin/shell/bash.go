package shell

import (
    "bytes"
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "os"
    "os/exec"
    "runtime"
    "sync"
    "syscall"
    "time"

    "harness/config"
    "harness/core/domain"
    "harness/internal/memory"
    "harness/internal/sandbox/srt"

    "github.com/creack/pty"
    "github.com/google/uuid"
    "golang.org/x/sys/unix"
)

type ShellProcess struct {
    ID       string
    Owner    domain.ToolCaller
    Process  *exec.Cmd
    Terminal *os.File

    mu   sync.Mutex

    done       chan struct{}    // shell process is final done. (not equal to shell pid kill)
    readerDone chan struct{}    // indicate the PTY,fake terminal's final done.
    closing    chan struct{}    // to see wether it's intended closing or unexpected.
    closeOnce  sync.Once

	output outputBuffer // wrapped with outputBuffer instead byte.Buffer 
                        // because it needs truncating; this in memory ShellProcess.ouput can grow very large.
	outputMu sync.Mutex 
    readErr error
}

type ShellTool struct {
    sessions map[string]*ShellProcess
    paths    config.Paths
    mu       sync.RWMutex
}

func NewShellTool(paths config.Paths) *ShellTool {
    return &ShellTool{
        sessions: make(map[string]*ShellProcess),
        paths:    paths,
    }
}


func (s *ShellTool) ToolDefinitions() []domain.ToolDefinition {
    const sessionParams = `{
        "type": "object",
        "properties": {
            "session_id": {"type": "string", "minLength": 1}
        },
        "required": ["session_id"],
        "additionalProperties": false
    }`

    return []domain.ToolDefinition{
        {
            Name:        "shell_create",
            Description: "Start a persistent Bash shell in your workspace. Use the returned session_id for later calls.",
            Parameters: json.RawMessage(`{
                "type": "object",
                "properties": {},
                "additionalProperties": false
            }`),
        },
        {
            Name:        "shell_write",
            Description: "Send input exactly as given. End a command with a newline to run it. Use shell_read for output.",
            Parameters: json.RawMessage(`{
                "type": "object",
                "properties": {
                    "session_id": {"type": "string", "minLength": 1},
                    "input": {"type": "string", "minLength": 1}
                },
                "required": ["session_id", "input"],
                "additionalProperties": false
            }`),
        },
        {
            Name:        "shell_read",
            Description: "Read and clear buffered output without waiting. Status indicates whether the shell is still running.",
            Parameters:  json.RawMessage(sessionParams),
        },
        {
            Name:        "shell_close",
            Description: "Close the shell and release its resources. Read any remaining output first.",
            Parameters:  json.RawMessage(sessionParams),
        },
    }
}

func (s *ShellTool) Execute(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
    result := domain.ToolResult{CallID: call.ID}
    if err := ctx.Err(); err != nil {
        return result, err
    }

    caller := call.Caller
    if caller == nil || caller.SessionID == "" || caller.AgentID == "" {
        return result, errors.New("missing session ID or agent ID")
    }

    raw := bytes.TrimSpace(call.Arguments)
    if !json.Valid(raw) || raw[0] != '{' {
        return result, fmt.Errorf("%s expects a JSON object", call.Name)
    }
    decode := func(args any) error {
        decoder := json.NewDecoder(bytes.NewReader(raw))
        decoder.DisallowUnknownFields()
        return decoder.Decode(args)
    }

    var output ShellOutput
    switch call.Name {
    case "shell_create":
        if err := decode(&struct{}{}); err != nil {
            return result, err
        }
        shell, err := s.createShell(*caller)
        if err != nil {
            return result, err
        }
        output = ShellOutput{SessionID: shell.ID, Status: ShellRunning}

    case "shell_write":
        var args ShellWriteArgs
        if err := decode(&args); err != nil {
            return result, err
        }
        if args.Input == "" {
            return result, errors.New("input is required")
        }
        if _, err := s.ownedShell(*caller, args.SessionID); err != nil {
            return result, err
        }
        if err := s.writeShell(args.SessionID, args.Input); err != nil {
            return result, err
        }
        output = ShellOutput{SessionID: args.SessionID, Status: ShellRunning}

    case "shell_read":
        var args ShellReadArgs
        if err := decode(&args); err != nil {
            return result, err
        }
        if _, err := s.ownedShell(*caller, args.SessionID); err != nil {
            return result, err
        }
        var err error
        output, err = s.readShell(args.SessionID)
        if err != nil {
            return result, err
        }

    case "shell_close":
        var args ShellCloseArgs
        if err := decode(&args); err != nil {
            return result, err
        }
        if _, err := s.ownedShell(*caller, args.SessionID); err != nil {
            return result, err
        }
        if err := s.closeShell(args.SessionID); err != nil {
            return result, err
        }
        output = ShellOutput{SessionID: args.SessionID, Status: ShellExited}

    default:
        return result, fmt.Errorf("unknown shell tool: %s", call.Name)
    }

    data, err := json.Marshal(output)
    if err != nil {
        return result, err
    }
    result.Content = string(data)
    return result, nil
}

/*
/ developer's note.
/ PATH is a dir where it stores other runnable file's dir. 
/ PATH is in this process' memory (also env var)
*/
func (s *ShellTool) createShell(caller domain.ToolCaller) (*ShellProcess, error) {

    // exec pkg's Command(name, args) returns a struct that describes a program. 
    // it returns 
    //  &Cmd {
    //     Path    string
    //     Args    []string
    //     Env     []string
    //     Dir     string

    //     Stdin   io.Reader
    //     Stdout  io.Writer
    //     Stderr  io.Writer

    //     Process *os.Process
    // }
    // Cmd.Start() or Cmd.Run()... more will run the program, which is now a process.

    agentWorkspace, err := s.paths.EnsureAgentWorkspace(caller.SessionID, caller.AgentID)
    if err != nil {
        return nil, err
    }
    if !caller.IsSubAgent {
        if err := memory.NewStore(s.paths).EnsureAgentMemory(caller.AgentID); err != nil {
            return nil, err
        }
    }
    policy, err := srt.NewSandboxPolicy(s.paths, caller)
    if err != nil {
        return nil, err
    }

    settingsPath, err := srt.WriteSettings(s.paths.SettingsDir, policy) // write policy json in settingsDir
    if err != nil {
        return nil, err
    }

    cmd := exec.Command(    //Command() has lookup to PATH in its logic
        "srt",
        "--settings",
        settingsPath,
        "--",
        "/bin/bash",
        "--noprofile",
        "--norc",
    )
    

    cmd.Env = shellEnv()
    cmd.Dir = agentWorkspace   //setting Current Working Directory, CWD. similar to `cd ~workdir`


    
    terminal, err := pty.Start(cmd)	// Wrapper to have a fake Terminal that talks to bash(shell), and has cmd.Start()
    if err != nil {
        _ = os.Remove(settingsPath)
        return nil, fmt.Errorf(
            "failed to start shell: %w", err,
        )
    }

    terminal, err = configurePTY(terminal)
    if err != nil {
        _ = cmd.Process.Kill()
        _ = cmd.Wait()
        _ = os.Remove(settingsPath)

        return nil, fmt.Errorf(
            "failed to configure PTY: %w", err,
        )
    }    
    

    shell := &ShellProcess{
        ID:       uuid.NewString(),
        Owner:    caller,
        Process:  cmd,
        Terminal: terminal,
        done:     make(chan struct{}),	// Done channel indicates wether This shellProcess is terminated, listening in the background goroutine below.
        readerDone: make(chan struct{}),
        closing:    make(chan struct{}),
        output:     newOutputBuffer(),    
    }

    s.mu.Lock()	// Check read/write to ShellTool. if someone using it waits, if this is using others will wait
    s.sessions[shell.ID] = shell
    s.mu.Unlock()

	//background go routine to listen to termination of cmd. If cmd terminates, it closes the shell.done channel. 
    go func() {	
        _ = cmd.Wait()
        _ = os.Remove(settingsPath)
        close(shell.done)
    }()
	
	//backgroun go routine to listen the output.
	// it start listening the output buffer in PYT in every iterations, and updates ShellTool's output buffer. 
	go shell.readOutput()

    return shell, nil
}

func (s *ShellTool) getShell( sessionID string) (*ShellProcess, error) {

    s.mu.RLock()
    shell, exists := s.sessions[sessionID] // other goroutines' mu.RLock() can race but no write. 
    s.mu.RUnlock()

    if !exists {
        return nil, fmt.Errorf(
            "shell not found: %s", sessionID,
        )
    }

    select {
    case <-shell.done:
        return nil, fmt.Errorf(
            "shell has exited: %s", sessionID,
        )
    default:
        return shell, nil
    }
}

func (s *ShellTool) writeShell(sessionID string, input string) error {

    shell, err := s.getShell(sessionID)
    if err != nil {
        return err
    }

    shell.mu.Lock()			// give mutex lock so that other writeShell can read/write shell only at a time.
    defer shell.mu.Unlock()

    _, err = shell.Terminal.Write([]byte(input))

    return err
}


func (s *ShellTool) closeShell(sessionID string) error {

    s.mu.RLock()
    shell, exists := s.sessions[sessionID]
    s.mu.RUnlock()

    if !exists {
        return fmt.Errorf(
            "shell not found: %s", sessionID,
        )
    }

    // Notify all goroutines that shutdown has started.
    // prevent calling twice and panic
    shell.closeOnce.Do(func() {
        close(shell.closing)
    })

    // Close PTY to interrupt the Reader and to exit for loop in readOutput goroutine.
    // Terminal.Close() => readOutput's isExpectedReadError checks close(closing) => err? or intentional
    if err := shell.Terminal.Close(); err != nil {
        if !errors.Is(err, os.ErrClosed) {
            return err
        }
    }

    // kill shell process, unless close(shell.done) already happened.
    select {
    case <-shell.done:
    default:
        err := shell.Process.Process.Kill() // this will trigger backgrond go routine listening cmd.Wait()

        if err != nil &&
            !errors.Is(err, os.ErrProcessDone) {
            return err
        }
    }

    // Wait for both goroutines to finish.
    timer := time.NewTimer(5 * time.Second)
    defer timer.Stop()

    channels := []<-chan struct{}{
        shell.done,
        shell.readerDone,
    }

    for _, done := range channels {
        select {    // select waits until it cas select one, unless there's a default.
        case <-done:
        case <-timer.C: // if timer rings before two channels closed, then return err
            return fmt.Errorf(
                "shell cleanup timed out: %s",
                sessionID,
            )
        }
    }

    // Remove only after successful cleanup.
    s.mu.Lock()
    if s.sessions[sessionID] == shell {
        delete(s.sessions, sessionID)
    }
    s.mu.Unlock()

    return nil
}


// It reads Terminal and WRITES bytes to ShellProcess' buffer (output outputBuffer)
// Running in background go routine when ShellTool is created
func (shell *ShellProcess) readOutput() {

    defer close(shell.readerDone)   
    defer shell.Terminal.Close()    // to actually clean up and turn off the Terminal(PTY) no matter 
                                    // n, err := shell.Terminal.Read(buf) returned err != nil by 
                                    // close(shell.closing) in closeShell, or by something else ("exit\n")

    buf := make([]byte, 4096)

    for {
        n, err := shell.Terminal.Read(buf)

        if n > 0 {
			// readOutput and readShell can race. So force them to hold outputMu.
            shell.outputMu.Lock()
            shell.output.append(buf[:n])
            shell.outputMu.Unlock()
        }

        if err != nil {
            if !shell.isExpectedReadError(err) {
                shell.outputMu.Lock()

                shell.readErr = err

                shell.outputMu.Unlock()
            }

            return
        }
    }
}

// return the data in ShellProcess's buffer (may be truncated) at this point.
func (s *ShellTool) readShell( sessionID string) (ShellOutput, error) {

    s.mu.RLock()
    shell, exists := s.sessions[sessionID]
    s.mu.RUnlock()

    if !exists {
        return ShellOutput{}, fmt.Errorf(
            "shell not found: %s", sessionID,
        )
    }

	// read the ShellTool.output, the read goroutine has accumulated.
	// then resest.
    shell.outputMu.Lock()
    content, truncated := shell.output.drain()
    readErr := shell.readErr
    shell.outputMu.Unlock()

    status := ShellRunning

    select {
    case <-shell.done:
        status = ShellExited
    default:
    }

    return ShellOutput{
        SessionID: sessionID,
        Content:   content,
        Status:    status,
        Truncated: truncated,
    }, readErr
}


/***********************
/ Helper functions below/
************************/

func (shell *ShellProcess) isExpectedReadError(
    err error,
) bool {

    if errors.Is(err, io.EOF) {
        return true
    }

    // Linux PTY slave disconnected
    if runtime.GOOS == "linux" &&
        errors.Is(err, syscall.EIO) {
        return true
    }

    // PTY intentionally closed during cleanup
    if errors.Is(err, os.ErrClosed) {
        select {
        case <-shell.closing:
            return true
        default:
            return false
        }
    }

    return false
}


// Close must interrupt a pending Read so the reader goroutine can exit.
func configurePTY(terminal *os.File) (*os.File, error) {
    if err := terminal.SetDeadline(time.Time{}); err == nil {
        return terminal, nil
    }
    defer terminal.Close()

    // On macOS, Go needs a non-blocking descriptor when os.NewFile runs.
    fd, err := unix.FcntlInt(terminal.Fd(), unix.F_DUPFD_CLOEXEC, 0)
    if err != nil {
        return nil, err
    }
    if err := unix.SetNonblock(fd, true); err != nil {
        _ = unix.Close(fd)
        return nil, err
    }

    ready := os.NewFile(uintptr(fd), terminal.Name())
    if err := ready.SetDeadline(time.Time{}); err != nil {
        _ = ready.Close()
        return nil, err
    }
    return ready, nil
}


func (s *ShellTool) ownedShell(
    caller domain.ToolCaller,
    shellID string,
) (*ShellProcess, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    shell, exists := s.sessions[shellID]
    if caller.AgentID == "" || caller.SessionID == "" || !exists || shell.Owner != caller {
        return nil, fmt.Errorf("shell not found")
    }
    return shell, nil
}

// Close an agent's shells on departure. Closing the tool stops all sessions.
func (s *ShellTool) CloseOwner(owner domain.ToolCaller) error {
    return s.closeMatching(&owner)
}

func (s *ShellTool) Close() error {
    return s.closeMatching(nil)
}

func (s *ShellTool) closeMatching(owner *domain.ToolCaller) error {
    s.mu.RLock()
    var ids []string
    for id, shell := range s.sessions {
        if owner == nil || shell.Owner == *owner {
            ids = append(ids, id)
        }
    }
    s.mu.RUnlock()

    var err error
    for _, id := range ids {
        err = errors.Join(err, s.closeShell(id))
    }
    return err
}

// Filesystem rules do not remove inherited credentials.
func shellEnv() []string {
    var env []string
    for _, key := range []string{"PATH", "HOME", "USER", "LOGNAME", "LANG", "LC_ALL", "LC_CTYPE", "TERM", "TMPDIR"} {
        if value, ok := os.LookupEnv(key); ok {
            env = append(env, key+"="+value)
        }
    }
    return env
}
