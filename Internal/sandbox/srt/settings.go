package srt

import (
    "encoding/json"
    "errors"
    "os"
    "path/filepath"
)

// Receives the workspace dir and policy struct and return path of the policy's json
func WriteSettings(dir string, policy SandboxPolicy) (string, error) {

	// must be absolute path, if not it's dangerous because agent could access it.
    if !filepath.IsAbs(dir) {
        return "", errors.New("settings directory must be absolute")
    }

    f, err := os.CreateTemp(dir, "srt-*.json")
    if err != nil {
        return "", err
    }

    path := f.Name()

    writeErr := json.NewEncoder(f).Encode(policy)
    closeErr := f.Close()

    if err := errors.Join(writeErr, closeErr); err != nil {
        return "", errors.Join(err, os.Remove(path))
    }

    return path, nil
}