package srt

import (
    "encoding/json"
    "errors"
    "os"
    "path/filepath"
)

// Receives the workspace dir and policy struct and return path of the policy's json
func WriteSettings(settingsDir string, policy SandboxPolicy) (string, error) {

	// must be absolute path, if not it's dangerous because agent could access it.
    if !filepath.IsAbs(settingsDir) {
        return "", errors.New("settings directory must be absolute")
    }

    f, err := os.CreateTemp(settingsDir, "srt-*.json")	// os.Files is a struct to wrap file descriptor.
												// later with that struct's method, we can sys call and kerner will be: let's lookup this fd... a ha you menat this file!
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