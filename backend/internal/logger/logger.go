package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Logger struct {
	baseDir     string
	currentFile *os.File
	currentDate string
	mu          sync.Mutex
}

func NewLogger(baseDir string) (*Logger, error) {
	if baseDir == "" {
		baseDir = "./logs"
	}
	l := &Logger{baseDir: baseDir}
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}
	if err := l.ensureFile(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *Logger) ensureFile() error {
	today := time.Now().Format("2006/01/02")
	if l.currentFile != nil && l.currentDate == today {
		return nil
	}
	if l.currentFile != nil {
		l.currentFile.Close()
		l.currentFile = nil
	}
	dateDir := filepath.Join(l.baseDir, time.Now().Format("2006/01"))
	if err := os.MkdirAll(dateDir, 0755); err != nil {
		return err
	}
	fp := filepath.Join(dateDir, time.Now().Format("02")+".log")
	f, err := os.OpenFile(fp, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	l.currentFile = f
	l.currentDate = today
	return nil
}

func (l *Logger) write(level, msg string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.ensureFile(); err != nil {
		return err
	}
	line := fmt.Sprintf("[%s] [%s] %s\n", time.Now().Format("2006-01-02 15:04:05"), level, msg)
	if _, err := l.currentFile.WriteString(line); err != nil {
		return err
	}
	fmt.Print(line)
	return nil
}

func (l *Logger) Info(format string, args ...interface{})  { l.write("INFO", fmt.Sprintf(format, args...)) }
func (l *Logger) Warn(format string, args ...interface{})  { l.write("WARN", fmt.Sprintf(format, args...)) }
func (l *Logger) Error(format string, args ...interface{}) { l.write("ERROR", fmt.Sprintf(format, args...)) }

func (l *Logger) GetWriter() io.Writer { return l }

func (l *Logger) Write(p []byte) (n int, err error) { return l.currentFile.Write(p) }

func (l *Logger) Close() error {
	if l.currentFile != nil {
		return l.currentFile.Close()
	}
	return nil
}
