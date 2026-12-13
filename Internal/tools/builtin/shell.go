package builtin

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
    Process  *exec.Cmd
    Terminal *os.File

    done chan struct{}
    mu   sync.Mutex

	output bytes.Buffer
	outputMu sync.Mutex 
}

type ShellTool struct {
    sessions map[string]*ShellProcess
    mu       sync.RWMutex
}

func NewShellTool() *ShellTool {
    return &ShellTool{
        sessions: make(map[string]*ShellProcess),
    }
}


func (s *ShellTool) ToolDefinition() []domain.ToolDefinition {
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


func (s *ShellTool) createShell( workDir string) (*ShellProcess, error) {

    cmd := exec.Command(
        "/bin/bash",
        "--noprofile",
        "--norc",
    )

    cmd.Dir = workDir

    terminal, err := pty.Start(cmd)	// Wrapper to have a fake Terminal that talks to bash(shell), and start cmd
    if err != nil {
        return nil, fmt.Errorf(
            "failed to start shell: %w", err,
        )
    }

    shell := &ShellProcess{
        ID:       uuid.NewString(),
        Process:  cmd,
        Terminal: terminal,
        done:     make(chan struct{}),	// Done channel indicates wether This shellProcess is terminated, listening in the background goroutine below.
    }

    s.mu.Lock()	// Check read/write to ShellTool. if someone using it waits, if this is using others will wait
    s.sessions[shell.ID] = shell
    s.mu.Unlock()

	//background go routine to listen to termination of cmd. If cmd terminates, it closes the shell.done channel. 
    go func() {	
        _ = cmd.Wait()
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

    s.mu.Lock()

    shell, exists := s.sessions[sessionID]

    if !exists {
        s.mu.Unlock()
        return fmt.Errorf(
            "shell not found: %s", sessionID,
        )
    }

    delete(s.sessions, sessionID)

    s.mu.Unlock()

    // Close PTY
    _ = shell.Terminal.Close()

    // Terminate the shell; if already done return nil, otherwise kill the process and 
	// wait the shell.done() be closed. 
	// The goroutine that has cmd.Wait() will listen to complete termination of cmd, and close its shell.done()
    select {
    case <-shell.done:
        return nil
    default:
        if err := shell.Process.Process.Kill(); err != nil {	// kills, but not waiting for final turn off
            if err != os.ErrProcessDone {
                return err
            }
        }
    }

    <-shell.done

    return nil
}


func (shell *ShellProcess) readOutput() {
    buf := make([]byte, 4096)

    for {
        n, err := shell.Terminal.Read(buf)

        if n > 0 {
			// readOutput and readShell can race. So force them to hold outputMu.
            shell.outputMu.Lock()
            shell.output.Write(buf[:n])
            shell.outputMu.Unlock()
        }

        if err != nil {
            return
        }
    }
}

func (s *ShellTool) readShell( sessionID string) (string, error) {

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
    defer shell.outputMu.Unlock()
    output := shell.output.String()
    shell.output.Reset()

    return output, nil
}