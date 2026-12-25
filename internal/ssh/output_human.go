package ssh

import (
	"io"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/dustin/go-humanize"
	"github.com/robherley/snips.sh/internal/tui/styles"
)

// humanPrinter renders results as styled notifications for people reading a terminal.
type humanPrinter struct {
	out io.Writer
}

func (p *humanPrinter) FileResult(r FileResult) error {
	p.fileSummary(r)
	p.fileURL(r)
	return nil
}

func (p *humanPrinter) SignedURL(r SignedURLResult) error {
	noti := Notification{
		Color: styles.Colors.Cyan,
		Title: "Signed URL Generated 📝",
		WithStyle: func(s *lipgloss.Style) {
			s.MarginTop(1)
		},
	}
	noti.Messagef("Expires at: %s", styles.C(styles.Colors.Yellow, r.Signed.ExpiresAt.Format(time.RFC3339)))
	noti.Render(p.out)

	noti = Notification{
		Title:   "URL 🔐",
		Message: hyperlink(r.Signed.URL),
		WithStyle: func(s *lipgloss.Style) {
			s.MarginTop(1)
		},
	}
	noti.Render(p.out)
	return nil
}

func (p *humanPrinter) Error(title, message string) error {
	renderError(p.out, title, message)
	return nil
}

// fileSummary renders the file's attributes and the ssh command to download it.
func (p *humanPrinter) fileSummary(r FileResult) {
	file := r.File

	visibility := styles.C(styles.Colors.White, "public")
	if file.Private {
		visibility = styles.C(styles.Colors.Red, "private")
	}

	attrs := make([]string, 0)
	kvp := map[string]string{
		"type":       styles.C(styles.Colors.White, file.Type),
		"size":       styles.C(styles.Colors.White, humanize.Bytes(file.Size)),
		"visibility": visibility,
	}
	if file.Name != "" {
		kvp["name"] = styles.C(styles.Colors.White, file.Name)
	}
	for k, v := range kvp {
		key := styles.C(styles.Colors.Muted, k+": ")
		attrs = append(attrs, key+v)
	}
	sort.Strings(attrs)

	noti := Notification{
		Color: styles.Colors.Green,
		Title: r.Title,
		WithStyle: func(s *lipgloss.Style) {
			s.MarginTop(1)
		},
	}
	noti.Messagef("id: %s\n%s", styles.C(styles.Colors.White, file.ID), strings.Join(attrs, styles.C(styles.Colors.Muted, " • ")))
	noti.Render(p.out)

	noti = Notification{
		Title:   "SSH 📠",
		Message: styles.C(styles.Colors.Blue, r.SSH),
		WithStyle: func(s *lipgloss.Style) {
			s.MarginTop(1)
		},
	}
	noti.Render(p.out)
}

// fileURL renders how to reach the file over http: its signed url, public url, or neither.
func (p *humanPrinter) fileURL(r FileResult) {
	if r.Signed != nil {
		noti := Notification{
			Title:   "URL 🔗",
			Message: hyperlink(r.Signed.URL),
		}
		noti.Render(p.out)

		noti = Notification{
			Title:   "Expiration ⌛",
			Message: styles.C(styles.Colors.Yellow, r.Signed.ExpiresAt.Local().Format(time.UnixDate)),
		}
		noti.Render(p.out)
		return
	}

	noti := Notification{
		Title:   "URL 🔗",
		Message: hyperlink(r.URL),
	}

	if r.File.Private {
		noti.Message = "<none> (requires a signed URL)"
	}

	noti.Render(p.out)
}

// renderError renders the red error notification shown when a command fails.
func renderError(w io.Writer, title, message string) {
	noti := Notification{
		Color: styles.Colors.Red,
		WithStyle: func(s *lipgloss.Style) {
			s.MarginTop(1)
		},
	}

	noti.Titlef("%s ⛔", title)
	noti.Message = message

	noti.Render(w)
}

// hyperlink styles url as an underlined, clickable terminal link.
func hyperlink(url string) string {
	return lipgloss.NewStyle().
		Foreground(styles.Colors.Blue).
		Underline(true).
		Hyperlink(url).
		Render(url)
}
