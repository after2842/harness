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