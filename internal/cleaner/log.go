package cleaner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gile/internal/config"
)

func WriteLog(report Report) error {
	path, err := logPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	now := time.Now().Format("2006-01-02 15:04")
	_, err = fmt.Fprintf(file, "%s  %s\n", now, report)

	return err
}

// LastRun returns the last line of the log, or "" before the first run.
func LastRun() string {
	path, err := logPath()
	if err != nil {
		return ""
	}

	log, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	lines := strings.Split(strings.TrimSpace(string(log)), "\n")

	return lines[len(lines)-1]
}

func logPath() (string, error) {
	folder, err := config.Dir()

	return filepath.Join(folder, "autoclean.log"), err
}
