package prompt

import (
	"errors"
	"testing"

	"charm.land/bubbles/v2/list"
	dbmock "github.com/robherley/snips.sh/internal/db/mock"
	"github.com/robherley/snips.sh/internal/snips"
	"github.com/robherley/snips.sh/internal/tui/feedback"
	"github.com/stretchr/testify/require"
)

func TestExtensionDialogKeepsFileTypeOnUpdateError(t *testing.T) {
	ctx := t.Context()
	database := dbmock.NewDB(t)
	file := &snips.File{ID: "file", Type: snips.FileTypeMarkdown}
	saveErr := errors.New("could not save file type")
	database.Files.EXPECT().Update(ctx, file).Return(saveErr).Once()

	dialog := newExtensionDialog(80)
	dialog.selector.SetItems([]list.Item{selectorItem{name: "go", ext: "go"}})
	cmd := dialog.submit(env{ctx: ctx, db: database.DB, file: file})

	require.Equal(t, FeedbackMsg{Feedback: feedback.Error(saveErr.Error())}, cmd())
	if file.Type != snips.FileTypeMarkdown {
		t.Errorf("file type after failed update = %q, want %q", file.Type, snips.FileTypeMarkdown)
	}
}
