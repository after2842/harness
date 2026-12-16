package config

import (
    "os"
    "path/filepath"
)

type Paths struct {
    RootDir      string
    SettingsDir  string
    WorkspaceDir string
}

func NewPaths() (Paths, error) {
    home, err := os.UserHomeDir()
    if err != nil {
        return Paths{}, err
    }

    root := filepath.Join(home, ".harness")

    return Paths{
        RootDir:      root,
        SettingsDir:  filepath.Join(root, "settings"),	// filepath handles '/' things + os based string attach. windows -> '\'
        WorkspaceDir: filepath.Join(root, "workspaces"),
    }, nil
}

// ensure the dir by NewPath exists, if not create one with parent dir.
func (p Paths) EnsureDirs() error {
    dirs := []string{
        p.SettingsDir,
        p.WorkspaceDir,
    }

    for _, dir := range dirs {
        if err := os.MkdirAll(dir, 0700); err != nil {	//MKdirAll creates parent dir + target dir. (/Users/Samuel/Workspace/.harness => /.harness is target and other parts are all parent)
														// 0700 -> 0: using octal. 7 -> 1(exec)+2(write)+4(read), which means User  has read/write/execute permission. 
														// _ _ _ _ -> first one indicates numeral system. second one User. third one Group. last one other than Group
            return err
        }
    }

    return nil
}