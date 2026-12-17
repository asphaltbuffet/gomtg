package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// ErrNoInput reports that no decklist was given and none can be piped in.
var ErrNoInput = errors.New("no decklist: give a file path, or pipe one in (use - for stdin)")

// OpenInput opens the file at path, or stdin if path is "-". An empty path also means
// stdin, but only when it is not a terminal, so a command never waits for typed input
// that the user did not know it wanted.
func OpenInput(path string, stdin io.Reader) (io.ReadCloser, error) {
	return openInput(path, stdin, isTerminal(stdin))
}

func openInput(path string, stdin io.Reader, terminal bool) (io.ReadCloser, error) {
	useStdin, err := readsStdin(path, terminal)
	if err != nil {
		return nil, err
	}

	if useStdin {
		return io.NopCloser(stdin), nil
	}

	return openFile(path)
}

// readsStdin reports whether the decklist comes from stdin. An empty path on a
// terminal is ErrNoInput. This is the only place that decides it.
func readsStdin(path string, terminal bool) (bool, error) {
	switch {
	case path == "-":
		return true, nil
	case path != "":
		return false, nil
	case terminal:
		return false, ErrNoInput
	default:
		return true, nil
	}
}

// openFile opens the decklist at path.
func openFile(path string) (io.ReadCloser, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading decklist: %w", err)
	}

	return f, nil
}

// isTerminal reports whether r is a terminal. Only a file can be one.
func isTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)

	return ok && term.IsTerminal(int(f.Fd()))
}
