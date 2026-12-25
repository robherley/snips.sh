package ssh

import (
	"fmt"
	"io"
	"time"

	"github.com/robherley/snips.sh/internal/snips"
)

const (
	OutputHuman = "human"
	OutputJSON  = "json"
	OutputYAML  = "yaml"
)

// OutputFormats are the values accepted by the -output flag.
var OutputFormats = []string{OutputHuman, OutputJSON, OutputYAML}

// Printer writes the result of an ssh command in a specific format.
type Printer interface {
	// FileResult prints a file that was just uploaded or updated.
	FileResult(r FileResult) error
	// SignedURL prints a signed url generated for an existing private file.
	SignedURL(r SignedURLResult) error
	// Error prints a failed command. It does not end the session.
	Error(title, message string) error
}

// FileResult is the outcome of an upload or content update.
type FileResult struct {
	// Title is the heading shown by the human format, e.g. "File Uploaded 📤".
	Title string
	File  *snips.File
	// URL is the file's public url. It is empty for private files.
	URL string
	// SSH is the command to download the file over ssh.
	SSH string
	// Signed is set when a private file was uploaded with -ttl.
	Signed *SignedURL
}

// SignedURLResult is the outcome of the sign command.
type SignedURLResult struct {
	File   *snips.File
	SSH    string
	Signed SignedURL
}

// SignedURL is a time-limited url for a private file.
type SignedURL struct {
	URL       string
	ExpiresAt time.Time
}

// NewPrinter returns the Printer for format, writing results to out and machine-readable errors to errOut.
func NewPrinter(format string, out, errOut io.Writer) (Printer, error) {
	switch format {
	case "", OutputHuman:
		return &humanPrinter{out: out}, nil
	case OutputJSON:
		return &jsonPrinter{out: out, errOut: errOut}, nil
	case OutputYAML:
		return &yamlPrinter{out: out, errOut: errOut}, nil
	default:
		return nil, fmt.Errorf("%w: unknown output format %q", ErrFlagParse, format)
	}
}

// IsHumanOutput reports whether format is the default, human-readable format.
func IsHumanOutput(format string) bool {
	return format == "" || format == OutputHuman
}
