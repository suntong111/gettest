// Package logger creates the reproduced VDM process logger.
package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

// New opens a line-buffered file logger and mirrors messages to stdout.
func New(path string) (*log.Logger, io.Closer, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, nil, fmt.Errorf("create log directory: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, nil, fmt.Errorf("open log file: %w", err)
	}
	return log.New(io.MultiWriter(os.Stdout, file), "", log.Ldate|log.Ltime|log.Lmicroseconds), file, nil
}
