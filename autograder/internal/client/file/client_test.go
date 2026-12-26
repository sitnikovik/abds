package file_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sitnikovik/buggles/expect"
	checkerr "github.com/sitnikovik/buggles/expect/errors"
	"github.com/sitnikovik/buggles/expect/strings"

	impl "github.com/sitnikovik/abds/autograder/internal/client/file"
)

func TestClient_Append(t *testing.T) {
	t.Parallel()

	t.Run("appends the lines to the file", func(t *testing.T) {
		t.Parallel()
		path := filepath.Join(t.TempDir(), "app.jsonl")
		err := impl.
			NewOS().
			Append(
				path,
				`{"level":"debug"}`,
				"not a json line",
			)
		written, readErr := os.ReadFile(path)
		assert.NoError(
			t,
			expect.All(
				checkerr.NoError(err),
				checkerr.NoError(readErr),
				strings.Equal(
					string(written),
					`{"level":"debug"}`+"\n"+"not a json line"+"\n",
				),
			),
		)
	})

	t.Run("fails when the file cannot be opened", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		err := impl.
			NewOS().
			Append(
				filepath.Join(dir, "no-such-dir", "app.jsonl"),
				"line",
			)
		assert.NoError(
			t,
			checkerr.Contains(err, "open"),
		)
	})
}
