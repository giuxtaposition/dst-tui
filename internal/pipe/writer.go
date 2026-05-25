package pipe

import (
	"fmt"
	"os"
)

type Writer interface {
	Write(pipePath, command string) error
}

type FileWriter struct{}

func (FileWriter) Write(pipePath, command string) error {
	f, err := os.OpenFile(pipePath, os.O_WRONLY, os.ModeNamedPipe)
	if err != nil {
		return fmt.Errorf("open pipe %s: %w", pipePath, err)
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, command)
	return err
}
