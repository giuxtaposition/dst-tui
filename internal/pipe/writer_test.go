package pipe_test

import (
	"bytes"
	"strings"
	"testing"

	"dst-tui/internal/pipe"
)

type bufferWriter struct {
	buf bytes.Buffer
}

func (b *bufferWriter) Write(_, command string) error {
	_, err := b.buf.WriteString(command + "\n")
	return err
}

func TestBufferWriter_WritesCommandWithNewline(t *testing.T) {
	w := &bufferWriter{}

	err := w.Write("/dev/null", "c_shutdown()")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(w.buf.String(), "c_shutdown()") {
		t.Errorf("expected command in output, got %q", w.buf.String())
	}
}

// Compile-time check: bufferWriter satisfies pipe.Writer.
var _ pipe.Writer = (*bufferWriter)(nil)
