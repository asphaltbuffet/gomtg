package cli

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/schollz/progressbar/v3"
	"golang.org/x/term"
)

const (
	mebibyte = 1 << 20

	// redrawEvery keeps the bar from slowing the download down.
	redrawEvery = 100 * time.Millisecond

	// barWidth is fixed, because the size of the terminal is not always known.
	barWidth = 30
)

// DownloadProgress shows how far a download is: as a bar on a terminal, and
// otherwise as one line at the start and one at the end.
type DownloadProgress struct {
	out      io.Writer
	what     string
	terminal bool

	bar         *progressbar.ProgressBar // nil unless out is a terminal
	done, total int64
}

// DownloadProgress returns a display on stderr for downloading what. In quiet mode
// it shows nothing.
func (w *OutputWriter) DownloadProgress(what string) *DownloadProgress {
	if w.quietMode {
		return &DownloadProgress{out: io.Discard, what: what}
	}

	f, ok := w.err.(*os.File) // only a file can be a terminal

	return &DownloadProgress{out: w.err, what: what, terminal: ok && term.IsTerminal(int(f.Fd()))}
}

// Start shows that the download begins, with the number of bytes to expect.
func (p *DownloadProgress) Start(total int64) {
	p.total = total

	if !p.terminal {
		fmt.Fprintf(p.out, "Downloading %s (%s)\n", p.what, mebibytes(total))
		return
	}

	p.bar = progressbar.NewOptions64(total,
		progressbar.OptionSetWriter(p.out),
		progressbar.OptionSetDescription("Downloading "+p.what),
		progressbar.OptionShowBytes(true),
		progressbar.OptionUseIECUnits(true),
		progressbar.OptionThrottle(redrawEvery),
		progressbar.OptionShowCount(),
		progressbar.OptionSetWidth(barWidth),
		progressbar.OptionClearOnFinish(),
	)
}

// Write counts data that has arrived. It never fails, because a display problem must
// not stop a download.
func (p *DownloadProgress) Write(data []byte) (int, error) {
	p.done += int64(len(data))

	if p.bar != nil {
		_ = p.bar.Set64(min(p.done, p.total))
	}

	return len(data), nil
}

// Stop removes the bar, or says how the download ended.
func (p *DownloadProgress) Stop() {
	switch {
	case p.bar != nil:
		_ = p.bar.Clear()
	case p.done < p.total:
		fmt.Fprintf(p.out, "Download stopped after %s of %s\n", mebibytes(p.done), mebibytes(p.total))
	default:
		fmt.Fprintf(p.out, "Downloaded %s\n", p.what)
	}
}

func mebibytes(n int64) string { return fmt.Sprintf("%.1f MiB", float64(n)/mebibyte) }
