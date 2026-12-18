package shell

import (
    "fmt"
    "os"
    "os/exec"
    "sync"

    "github.com/creack/pty"
    "github.com/google/uuid"
)

type ShellProcess struct {
    ID       string
    OwnerID  string
    Process  *exec.Cmd
    Terminal *os.File

    done chan struct{}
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
    paths   srt.Paths,
    mu       sync.RWMutex,
}

func NewShellTool(paths srt.Paths) *ShellTool {
    if err != nil {
        return err
    }
    return &ShellTool{
        sessions: make(map[string]*ShellProcess),
        paths:    paths,
    }
}


func (s *ShellTool) ToolDefinitions() []domain.ToolDefinition {
    return []domain.ToolDefinition{
        {
            Name: "shell_create",
            Description: `Create a new persistent sandboxed shell session.
Returns a shell session ID that can be reused in subsequent tool calls.`,
            Parameters: json.RawMessage(`{
                "type": "object",
                "properties": {
                    "workdir": {
                        "type": "string",
                        "description": "Initial working directory within the allowed workspace."
                    }
                },
                "required": ["workdir"],
                "additionalProperties": false
            }`),
        },
        {
            Name: "shell_write",
            Description: `Send input to an existing shell session.
The shell preserves its working directory, environment variables,
and running processes. Include a newline to submit a command.`,
            Parameters: json.RawMessage(`{
                "type": "object",
                "properties": {
                    "session_id": {
                        "type": "string",
                        "description": "ID of the existing shell session."
                    },
                    "input": {
                        "type": "string",
                        "description": "Input to send to the shell or running program."
                    }
                },
                "required": ["session_id", "input"],
                "additionalProperties": false
            }`),
        },
        {
            Name: "shell_read",
            Description: `Read available output from an existing shell session
without waiting indefinitely for the running process to finish.`,
            Parameters: json.RawMessage(`{
                "type": "object",
                "properties": {
                    "session_id": {
                        "type": "string",
                        "description": "ID of the shell session to read from."
                    }
                },
                "required": ["session_id"],
                "additionalProperties": false
            }`),
        },
        {
            Name: "shell_list",
            Description: `List shell sessions owned by the current agent session,
including their IDs and current status.`,
            Parameters: json.RawMessage(`{
                "type": "object",
                "properties": {},
                "additionalProperties": false
            }`),
        },
        {
            Name: "shell_close",
            Description: `Terminate an existing shell session and release
its associated processes and resources.`,
            Parameters: json.RawMessage(`{
                "type": "object",
                "properties": {
                    "session_id": {
                        "type": "string",
                        "description": "ID of the shell session to terminate."
                    }
                },
                "required": ["session_id"],
                "additionalProperties": false
            }`),
        },
    }
}

func (s *ShellTool)Execute(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error){

}
/*
/ developer's note.
/ PATH is a dir where it stores other runnable file's dir. 
/ PATH is in this process' memory (also env var)
*/
func (s *ShellTool) createShell(sessionID string, agentID string) (*ShellProcess, error) {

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

    policy := srt.NewSandboxPolicy(sessionID, agentID, s.paths.SettingsDir) // sandbox policy struct
    settingsPath, err := srt.WriteSettings(settingsDir, policy) // write policy json in settingsDir

    if err != nil {
        return err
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
    

    cmd.Dir = workDir   //setting Current Working Directory, CWD. similar to `cd ~workdir`


    
    terminal, err := pty.Start(cmd)	// Wrapper to have a fake Terminal that talks to bash(shell), and has cmd.Start()
    if err != nil {
        return nil, fmt.Errorf(
            "failed to start shell: %w", err,
        )
    }    
    if err = configurePTY(terminal); err != nil {
        _ = cmd.Process.Kill()
        _ = terminal.Close()
        _ = cmd.Wait()

        return nil, fmt.Errorf(
            "failed to configure PTY: %w", err,
        )
    }    
    

    shell := &ShellProcess{
        ID:       uuid.NewString(),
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
	go readOutput()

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
        s.mu.Unlock()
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

    for _, done := channels{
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
    delete(s.sessions, sessionID)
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
func (s *ShellTool) readShell( sessionID string) (domain.ShellOutput, error) {

    s.mu.RLock()
    shell, exists := s.sessions[sessionID]
    s.mu.RUnlock()

    if !exists {
        return "", fmt.Errorf(
            "shell not found: %s", sessionID,
        )
    }

	// read the ShellTool.output, the read goroutine has accumulated.
	// then resest.
    shell.outputMu.Lock()
    content, truncated := shell.output.drain()
    readErr := shell.readErr
    shell.outputMu.Unlock()

    status := domain.ShellRunning

    select {
    case <-shell.done:
        status = domain.ShellExited
    default:
    }

    return domain.ShellOutput{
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


// Need non blocking mode to enable; Close() stops terminal's Read() or I/O deadline
func configurePTY(terminal *os.File) error {
    raw, err := terminal.SyscallConn()
    if err != nil {
        return err
    }

    var setupErr error

    err = raw.Control(func(fd uintptr) {
        setupErr = syscall.SetNonblock(int(fd), true)
    })

    if err != nil {
        return err
    }

    if setupErr != nil {
        return setupErr
    }

    // Verify that Go supports deadlines for this PTY.
    return terminal.SetDeadline(time.Time{})
}


func (s *ShellTool) ownedShell(
    ownerID string,
    shellID string,
) (*ShellProcess, error) {

    s.mu.RLock()
    defer s.mu.RUnlock()

    shell, exists := s.sessions[shellID]

    if ownerID == "" ||
        !exists ||
        shell.ownerID != ownerID {

        return nil, fmt.Errorf("shell not found")
    }

    return shell, nil
}