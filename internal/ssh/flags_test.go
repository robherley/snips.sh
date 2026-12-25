package ssh_test

import (
	"cmp"
	"io"
	"testing"
	"time"

	"github.com/robherley/snips.sh/internal/ssh"
	"github.com/stretchr/testify/assert"
)

func TestUploadFlags(t *testing.T) {
	testcases := []struct {
		name string
		args []string
		want ssh.UploadFlags
		err  error
	}{
		{
			name: "no flags",
			args: []string{},
			want: ssh.UploadFlags{
				Private:   false,
				Extension: "",
				TTL:       time.Duration(0),
			},
		},
		{
			name: "private",
			args: []string{"-private"},
			want: ssh.UploadFlags{
				Private:   true,
				Extension: "",
				TTL:       time.Duration(0),
			},
		},
		{
			name: "extension",
			args: []string{"-ext", "txt"},
			want: ssh.UploadFlags{
				Private:   false,
				Extension: "txt",
				TTL:       time.Duration(0),
			},
		},
		{
			name: "private and extension",
			args: []string{"-private", "-ext", "txt"},
			want: ssh.UploadFlags{
				Private:   true,
				Extension: "txt",
				TTL:       time.Duration(0),
			},
		},
		{
			name: "private and ttl",
			args: []string{"-private", "-ttl", "1w2d3m4s"},
			want: ssh.UploadFlags{
				Private:   true,
				Extension: "",
				TTL:       1*7*24*time.Hour + 2*24*time.Hour + 3*time.Minute + 4*time.Second,
			},
		},
		{
			name: "private ttl and burn",
			args: []string{"-private", "-ttl", "1h", "-burn"},
			want: ssh.UploadFlags{
				Private: true,
				Burn:    true,
				TTL:     time.Hour,
			},
		},
		{
			name: "burn without ttl",
			args: []string{"-private", "-burn"},
			err:  ssh.ErrFlagRequired,
		},
		{
			name: "burn without private",
			args: []string{"-ttl", "1h", "-burn"},
			err:  ssh.ErrFlagRequired,
		},
		{
			name: "ttl only",
			args: []string{"-ttl", "30s"},
			want: ssh.UploadFlags{
				Private:   false,
				Extension: "",
				TTL:       30 * time.Second,
			},
			err: ssh.ErrFlagRequired,
		},
		{
			name: "name",
			args: []string{"-name", "deploy-notes"},
			want: ssh.UploadFlags{
				Name: "deploy-notes",
			},
		},
		{
			name: "output json",
			args: []string{"-output", "json"},
			want: ssh.UploadFlags{
				Output: ssh.OutputJSON,
			},
		},
		{
			name: "output yaml with private and ttl",
			args: []string{"-private", "-ttl", "1h", "-output", "yaml"},
			want: ssh.UploadFlags{
				Private: true,
				TTL:     time.Hour,
				Output:  ssh.OutputYAML,
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var got ssh.UploadFlags
			err := got.Parse(io.Discard, tc.args)

			if tc.err != nil {
				assert.ErrorIs(t, err, tc.err)
			} else {
				assert.Equal(t, tc.want.Extension, got.Extension)
				assert.Equal(t, tc.want.Private, got.Private)
				assert.Equal(t, tc.want.Burn, got.Burn)
				assert.Equal(t, tc.want.TTL, got.TTL)
				assert.Equal(t, tc.want.Name, got.Name)
				assert.Equal(t, cmp.Or(tc.want.Output, ssh.OutputHuman), got.Output)
			}
		})
	}
}

func TestAPIKeyCreateFlagsRejectsNegativeTTL(t *testing.T) {
	var got ssh.APIKeyCreateFlags
	err := got.Parse(io.Discard, []string{"-name", "ci", "-ttl", "-1h"})

	assert.ErrorIs(t, err, ssh.ErrFlagParse)
}

func TestRenameFlags(t *testing.T) {
	testcases := []struct {
		name string
		args []string
		want ssh.RenameFlags
		arg0 string
	}{
		{
			name: "name argument",
			args: []string{"deploy-notes"},
			want: ssh.RenameFlags{Remove: false},
			arg0: "deploy-notes",
		},
		{
			name: "remove",
			args: []string{"-rm"},
			want: ssh.RenameFlags{Remove: true},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var got ssh.RenameFlags
			err := got.Parse(io.Discard, tc.args)

			assert.NoError(t, err)
			assert.Equal(t, tc.want.Remove, got.Remove)
			assert.Equal(t, tc.arg0, got.Arg(0))
		})
	}
}

func TestSignFlags(t *testing.T) {
	testcases := []struct {
		name string
		args []string
		want ssh.SignFlags
		err  error
	}{
		{
			name: "no flags",
			args: []string{},
			err:  ssh.ErrFlagRequired,
		},
		{
			name: "ttl",
			args: []string{"-ttl", "1w2d3m4s"},
			want: ssh.SignFlags{
				TTL: 1*7*24*time.Hour + 2*24*time.Hour + 3*time.Minute + 4*time.Second,
			},
		},
		{
			name: "ttl and burn",
			args: []string{"-ttl", "1h", "-burn"},
			want: ssh.SignFlags{
				TTL:  time.Hour,
				Burn: true,
			},
		},
		{
			name: "burn without ttl",
			args: []string{"-burn"},
			err:  ssh.ErrFlagRequired,
		},
		{
			name: "ttl and output json",
			args: []string{"-ttl", "1h", "-output", "json"},
			want: ssh.SignFlags{
				TTL:    time.Hour,
				Output: ssh.OutputJSON,
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var got ssh.SignFlags
			err := got.Parse(io.Discard, tc.args)

			if tc.err != nil {
				assert.ErrorIs(t, err, tc.err)
			} else {
				assert.Equal(t, tc.want.TTL, got.TTL)
				assert.Equal(t, tc.want.Burn, got.Burn)
				assert.Equal(t, cmp.Or(tc.want.Output, ssh.OutputHuman), got.Output)
			}
		})
	}
}

func TestUpdateFileContentFlags(t *testing.T) {
	testcases := []struct {
		name string
		args []string
		want ssh.UpdateFileContentFlags
		err  error
	}{
		{
			name: "no flags",
			args: []string{},
		},
		{
			name: "extension and output",
			args: []string{"-ext", "go", "-output", "json"},
			want: ssh.UpdateFileContentFlags{
				Extension: "go",
				Output:    ssh.OutputJSON,
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			var got ssh.UpdateFileContentFlags
			err := got.Parse(io.Discard, tc.args)

			if tc.err != nil {
				assert.ErrorIs(t, err, tc.err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.want.Extension, got.Extension)
				assert.Equal(t, cmp.Or(tc.want.Output, ssh.OutputHuman), got.Output)
			}
		})
	}
}

func TestOutputFlagRejectsUnknownFormat(t *testing.T) {
	parsers := map[string]func(args []string) error{
		"upload": func(args []string) error { return (&ssh.UploadFlags{}).Parse(io.Discard, args) },
		"update": func(args []string) error { return (&ssh.UpdateFileContentFlags{}).Parse(io.Discard, args) },
		"sign": func(args []string) error {
			return (&ssh.SignFlags{}).Parse(io.Discard, append([]string{"-ttl", "1h"}, args...))
		},
	}

	for name, parse := range parsers {
		t.Run(name, func(t *testing.T) {
			err := parse([]string{"-output", "xml"})
			assert.ErrorContains(t, err, `invalid value "xml" for flag -output`)
		})
	}
}
