package services

import (
	"path/filepath"
	"runtime"
)

// BackendRootDir resolves the backend project root independent of process cwd.
func BackendRootDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

// UploadsRootDir is the canonical uploads directory used by handlers, renderer and router.
func UploadsRootDir() string {
	return filepath.Join(BackendRootDir(), "storage", "uploads")
}
