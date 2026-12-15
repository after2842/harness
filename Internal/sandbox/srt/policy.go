/*
/ Developer's note:
/ The lifecycle of a program must need Kernel.
/ When it runs, it needs Kernel. During its run it needs Kernel, and even end needs Kernel. 
/ srt, a program, ask Kernel via syscall to limit read and write of other files in a path.
/ For example, /usr/bin/git (let's say git is a runnable file) or /usr/credentials/aws_cred.txt
/ If I put the path to them for readDeny/writeDeny, the bash process can't read and write to that path.
/ Because bash anyways needs syscall to Kernel for read() or write(), at least for the first time, and kernel follows policy by srt for any subprocess, like bash, of it.
/ However in macOS, execuing a runnable file is doable even though readPocily restricts to read to that runnable file's path.
/ It is because, program execution request syscall isn't a read/write of bash. 
/ Though this is not critical because sensive data can be leaked only when it's embedded in code binary,
/ be aware of that.
*/

package srt

import (
    "path/filepath"
)

type SandboxPolicy struct {
    Filesystem FilesystemPolicy `json:"filesystem"`
    Network    NetworkPolicy    `json:"network"`
}

type FilesystemPolicy struct {
    DenyRead   []string `json:"denyRead"`
    AllowRead  []string `json:"allowRead"`
    AllowWrite []string `json:"allowWrite"`
    DenyWrite  []string `json:"denyWrite"`
}

type NetworkPolicy struct {
    AllowedDomains []string `json:"allowedDomains"`
    DeniedDomains  []string `json:"deniedDomains"`
}


func NewSandboxPolicy(workspace string) SandboxPolicy {

    sensitivePaths := []string{
        filepath.Join(workspace, "**/.env*"),
        filepath.Join(workspace, "**/.git"),
        filepath.Join(workspace, "**/.ssh"),
        filepath.Join(workspace, "**/*.pem"),
    }

    return SandboxPolicy{
        Filesystem: FilesystemPolicy{
            DenyRead: append(
                []string{"/"},
                sensitivePaths...,
            ),

            AllowRead: []string{
                "/bin",
                "/usr/bin",
                "/usr/lib",
                "/usr/share",
                "/System/Library",
                "/dev/null",
                workspace,
            },

            AllowWrite: []string{
                workspace,
            },

            DenyWrite: append(
                []string{"/tmp/claude"},
                sensitivePaths...,
            ),
        },

        Network: NetworkPolicy{
            AllowedDomains: []string{},
            DeniedDomains:  []string{},
        },
    }
}