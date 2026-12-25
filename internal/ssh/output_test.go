package ssh_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/robherley/snips.sh/internal/snips"
	"github.com/robherley/snips.sh/internal/ssh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

var (
	outputTime    = time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	outputExpires = outputTime.Add(time.Hour)
	outputSigned  = "http://localhost:8080/f/AbCdEf1234?exp=1798200000&sig=c2lnbmF0dXJl"
	outputSSH     = "ssh f:AbCdEf1234@localhost -p 2222"
)

func outputFile(mutate func(f *snips.File)) *snips.File {
	f := &snips.File{ID: "AbCdEf1234", Size: 3, Type: "plaintext", CreatedAt: outputTime, UpdatedAt: outputTime}
	if mutate != nil {
		mutate(f)
	}
	return f
}

func TestHumanPrinterMatchesGolden(t *testing.T) {
	// the signed upload shows its expiry in the server's local time
	local := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = local })

	public := outputFile(nil)
	named := outputFile(func(f *snips.File) { f.Name = "my-notes" })
	private := outputFile(func(f *snips.File) { f.Private = true })

	testcases := []struct {
		golden string
		print  func(p ssh.Printer) error
	}{
		{
			golden: "upload_public",
			print: func(p ssh.Printer) error {
				return p.FileResult(ssh.FileResult{Title: "File Uploaded 📤", File: public, URL: "http://localhost:8080/f/AbCdEf1234", SSH: outputSSH})
			},
		},
		{
			golden: "upload_named",
			print: func(p ssh.Printer) error {
				return p.FileResult(ssh.FileResult{Title: "File Uploaded 📤", File: named, URL: "http://localhost:8080/f/AbCdEf1234/n/my-notes", SSH: outputSSH})
			},
		},
		{
			golden: "upload_private",
			print: func(p ssh.Printer) error {
				return p.FileResult(ssh.FileResult{Title: "File Uploaded 📤", File: private, SSH: outputSSH})
			},
		},
		{
			golden: "upload_private_signed",
			print: func(p ssh.Printer) error {
				return p.FileResult(ssh.FileResult{Title: "File Uploaded 📤", File: private, SSH: outputSSH, Signed: &ssh.SignedURL{URL: outputSigned, ExpiresAt: outputExpires}})
			},
		},
		{
			golden: "update_public",
			print: func(p ssh.Printer) error {
				return p.FileResult(ssh.FileResult{Title: "File Updated 📤", File: public, URL: "http://localhost:8080/f/AbCdEf1234", SSH: outputSSH})
			},
		},
		{
			golden: "sign",
			print: func(p ssh.Printer) error {
				return p.SignedURL(ssh.SignedURLResult{File: private, SSH: outputSSH, Signed: ssh.SignedURL{URL: outputSigned, ExpiresAt: outputExpires}})
			},
		},
		{
			golden: "error",
			print: func(p ssh.Printer) error {
				return p.Error("Unable to create file", "Invalid name \"bad!\": names must be valid\nRequest ID: REQ123")
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.golden, func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join("testdata", tc.golden+".golden"))
			require.NoError(t, err)

			var out bytes.Buffer
			p, err := ssh.NewPrinter(ssh.OutputHuman, &out, &bytes.Buffer{})
			require.NoError(t, err)
			require.NoError(t, tc.print(p))

			assert.Equal(t, string(want), out.String())
		})
	}
}

func TestMachinePrinters(t *testing.T) {
	private := outputFile(func(f *snips.File) { f.Private = true })
	named := outputFile(func(f *snips.File) { f.Name = "my-notes" })

	testcases := []struct {
		name    string
		result  ssh.FileResult
		url     any
		expires any
		hasName bool
	}{
		{
			name:    "public named",
			result:  ssh.FileResult{File: named, URL: "http://localhost:8080/f/AbCdEf1234/n/my-notes", SSH: outputSSH},
			url:     "http://localhost:8080/f/AbCdEf1234/n/my-notes",
			hasName: true,
		},
		{
			name:   "private without ttl",
			result: ssh.FileResult{File: private, SSH: outputSSH},
		},
		{
			name:    "private with ttl",
			result:  ssh.FileResult{File: private, SSH: outputSSH, Signed: &ssh.SignedURL{URL: outputSigned, ExpiresAt: outputExpires}},
			url:     outputSigned,
			expires: "2026-12-25T13:00:00Z",
		},
	}

	decoders := map[string]func(data []byte, v any) error{
		ssh.OutputJSON: json.Unmarshal,
		ssh.OutputYAML: yaml.Unmarshal,
	}

	for format, decode := range decoders {
		for _, tc := range testcases {
			t.Run(format+"/"+tc.name, func(t *testing.T) {
				var out, errOut bytes.Buffer
				p, err := ssh.NewPrinter(format, &out, &errOut)
				require.NoError(t, err)
				require.NoError(t, p.FileResult(tc.result))

				assert.NotContains(t, out.String(), "\x1b", "machine output must not contain escape codes")
				assert.Empty(t, errOut.String())

				var got map[string]any
				require.NoError(t, decode(out.Bytes(), &got))

				assert.Equal(t, "AbCdEf1234", got["id"])
				assert.Equal(t, tc.result.File.Private, got["private"])
				assert.Equal(t, "plaintext", got["type"])
				assert.Equal(t, outputSSH, got["ssh"])
				assert.Contains(t, got, "url", "url is always present, null when there is none")
				assert.Contains(t, got, "expires_at", "expires_at is always present, null when there is none")
				assert.Equal(t, tc.url, got["url"])
				assert.Equal(t, tc.hasName, got["name"] != nil)

				switch expires := got["expires_at"].(type) {
				case time.Time: // yaml decodes timestamps
					assert.Equal(t, tc.expires, expires.Format(time.RFC3339))
				default:
					assert.Equal(t, tc.expires, expires)
				}
			})
		}
	}
}

func TestMachinePrinterErrorsGoToStderr(t *testing.T) {
	for _, format := range []string{ssh.OutputJSON, ssh.OutputYAML} {
		t.Run(format, func(t *testing.T) {
			var out, errOut bytes.Buffer
			p, err := ssh.NewPrinter(format, &out, &errOut)
			require.NoError(t, err)

			require.NoError(t, p.Error("Unable to upload file", "File is empty!"))

			assert.Empty(t, out.String())
			assert.Equal(t, "Unable to upload file: File is empty!\n", errOut.String())
		})
	}
}

func TestNewPrinterRejectsUnknownFormat(t *testing.T) {
	_, err := ssh.NewPrinter("xml", &bytes.Buffer{}, &bytes.Buffer{})
	assert.ErrorIs(t, err, ssh.ErrFlagParse)
}
