package scryfall

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"

	"github.com/goccy/go-json"
)

// EntryError reports a line of the bulk file that could not be used. Reading can
// go on after it.
type EntryError struct {
	Line int
	Err  error
}

// Error implements error.
func (e *EntryError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }

// Unwrap returns the reason the line could not be used.
func (e *EntryError) Unwrap() error { return e.Err }

// Reader reads Cards and Printings from a bulk file.
type Reader struct {
	lines *bufio.Reader
	line  int
}

// NewReader returns a Reader for a compressed bulk file, as returned by
// [Client.Download].
func NewReader(r io.Reader) (*Reader, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("decompressing card data: %w", err)
	}

	return &Reader{lines: bufio.NewReader(gz)}, nil
}

// Lines returns the number of lines read so far.
func (r *Reader) Lines() int { return r.line }

// Next returns the next Printing of a Card, passing over tokens and other objects
// that are not Cards. It returns [io.EOF] at the end, an [EntryError] for a line
// that has to be skipped, and any other error if the file cannot be read further.
func (r *Reader) Next() (*Entry, error) {
	for {
		text, err := r.lines.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("reading card data: %w", err)
		}

		text = bytes.TrimSpace(text)
		if len(text) == 0 {
			if err != nil {
				return nil, io.EOF
			}
			continue
		}
		r.line++

		var e entry
		if err = json.Unmarshal(text, &e); err != nil {
			return nil, &EntryError{Line: r.line, Err: err}
		}
		if !e.isCard() {
			continue
		}

		out, err := e.convert()
		if err != nil {
			return nil, &EntryError{Line: r.line, Err: err}
		}

		return out, nil
	}
}
