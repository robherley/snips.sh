package ssh

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"gopkg.in/yaml.v3"
)

// fileOutput is the machine-readable shape of a file result. The file fields
// match the REST API's File schema, so scripts can use either interface.
type fileOutput struct {
	ID        string     `json:"id" yaml:"id"`
	Name      string     `json:"name,omitempty" yaml:"name,omitempty"`
	Size      uint64     `json:"size" yaml:"size"`
	Private   bool       `json:"private" yaml:"private"`
	Type      string     `json:"type" yaml:"type"`
	CreatedAt time.Time  `json:"created_at" yaml:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" yaml:"updated_at"`
	URL       *string    `json:"url" yaml:"url"`
	SSH       string     `json:"ssh" yaml:"ssh"`
	ExpiresAt *time.Time `json:"expires_at" yaml:"expires_at"`
}

func newFileOutput(r FileResult) fileOutput {
	out := fileOutput{
		ID:        r.File.ID,
		Name:      r.File.Name,
		Size:      r.File.Size,
		Private:   r.File.Private,
		Type:      r.File.Type,
		CreatedAt: r.File.CreatedAt.UTC(),
		UpdatedAt: r.File.UpdatedAt.UTC(),
		SSH:       r.SSH,
	}

	switch {
	case r.Signed != nil:
		url := r.Signed.URL
		expires := r.Signed.ExpiresAt.UTC()
		out.URL = &url
		out.ExpiresAt = &expires
	case r.URL != "":
		url := r.URL
		out.URL = &url
	}

	return out
}

// writeMachineError writes a plain-text error, so stdout only ever holds a result.
func writeMachineError(w io.Writer, title, message string) error {
	_, err := fmt.Fprintf(w, "%s: %s\n", title, message)
	return err
}

// jsonPrinter writes each result as a single JSON object.
type jsonPrinter struct {
	out    io.Writer
	errOut io.Writer
}

func (p *jsonPrinter) FileResult(r FileResult) error {
	return json.NewEncoder(p.out).Encode(newFileOutput(r))
}

func (p *jsonPrinter) SignedURL(r SignedURLResult) error {
	return p.FileResult(FileResult{File: r.File, SSH: r.SSH, Signed: &r.Signed})
}

func (p *jsonPrinter) Error(title, message string) error {
	return writeMachineError(p.errOut, title, message)
}

// yamlPrinter writes each result as a single YAML document.
type yamlPrinter struct {
	out    io.Writer
	errOut io.Writer
}

func (p *yamlPrinter) FileResult(r FileResult) error {
	enc := yaml.NewEncoder(p.out)
	if err := enc.Encode(newFileOutput(r)); err != nil {
		return err
	}
	return enc.Close()
}

func (p *yamlPrinter) SignedURL(r SignedURLResult) error {
	return p.FileResult(FileResult{File: r.File, SSH: r.SSH, Signed: &r.Signed})
}

func (p *yamlPrinter) Error(title, message string) error {
	return writeMachineError(p.errOut, title, message)
}
