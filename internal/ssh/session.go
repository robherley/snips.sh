package ssh

import (
	"fmt"
	"strings"

	"charm.land/ssh"
	"github.com/robherley/snips.sh/internal/logger"
)

type UserSession struct {
	ssh.Session
}

func (sesh *UserSession) UserID() string {
	return sesh.Context().Value(UserIDContextKey).(string)
}

func (sesh *UserSession) PublicKeyFingerprint() string {
	return sesh.Context().Value(FingerprintContextKey).(string)
}

func (sesh *UserSession) RequestID() string {
	return sesh.Context().Value(RequestIDContextKey).(string)
}

func (sesh *UserSession) IsFileRequest() bool {
	return strings.HasPrefix(sesh.User(), FileRequestPrefix) || sesh.IsNamedFileRequest()
}

func (sesh *UserSession) IsNamedFileRequest() bool {
	return strings.HasPrefix(sesh.User(), NamedFileRequestPrefix)
}

func (sesh *UserSession) IsContentUpdate() bool {
	return strings.HasSuffix(sesh.User(), ":content")
}

func (sesh *UserSession) RequestedFileID() string {
	id := strings.TrimPrefix(sesh.User(), FileRequestPrefix)
	id = strings.TrimSuffix(id, ":content")
	return id
}

func (sesh *UserSession) RequestedFileName() string {
	name := strings.TrimPrefix(sesh.User(), NamedFileRequestPrefix)
	name = strings.TrimSuffix(name, ":content")
	return name
}

// Error logs err, renders a human-readable error to stdout and exits with a non-zero status.
func (sesh *UserSession) Error(err error, title string, f string, v ...interface{}) {
	sesh.Fail(&humanPrinter{out: sesh}, err, title, f, v...)
}

// Fail logs err, prints it with p and exits with a non-zero status.
func (sesh *UserSession) Fail(p Printer, err error, title string, f string, v ...interface{}) {
	log := logger.From(sesh.Context())
	log.Error(title, "err", err)

	message := fmt.Sprintf(f, v...)
	if sesh.RequestID() != "" {
		message += "\nRequest ID: " + sesh.RequestID()
	}

	if perr := p.Error(title, message); perr != nil {
		log.Warn("unable to print error", "err", perr)
	}
	_ = sesh.Exit(1)
}

func (sesh *UserSession) IsPTY() bool {
	_, _, isPty := sesh.Pty()
	return isPty
}
