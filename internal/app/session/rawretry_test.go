package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/volodymyrsmirnov/choix/internal/store"
)

// openRetryStore opens a fresh state.db holding one failed camera RAW.
func openRetryStore(t *testing.T) (*store.Store, int64) {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".choix"), 0o755); err != nil { //nolint:gosec // test dir
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(root, ".choix", "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	id, err := st.Files().Insert(store.File{Path: "DSC_0001.NEF", Size: 1, Mtime: 1, ContentHash: "h", Kind: "photo", Format: "raf", ScanStatus: "discovered"})
	if err != nil {
		t.Fatal(err)
	}
	return st, id
}

func failRow(t *testing.T, st *store.Store, id int64) {
	t.Helper()
	if err := st.Files().UpdateStatus(id, "failed", "thumb: decode: ImageIO made no thumbnail"); err != nil {
		t.Fatal(err)
	}
}

func status(t *testing.T, st *store.Store, id int64) string {
	t.Helper()
	f, err := st.Files().GetByID(id)
	if err != nil {
		t.Fatal(err)
	}
	return f.ScanStatus
}

// Failed RAWs are retried once per environment (macOS and app version):
// the first walk in a new one resets them, later walks leave a file that
// still fails alone, and a new environment retries it again.
func TestRetryFailedRAWOnce(t *testing.T) {
	st, id := openRetryStore(t)
	ctx := context.Background()
	failRow(t, st, id)

	if err := retryFailedRAWOnce(ctx, st, "15.8/2.4.0"); err != nil {
		t.Fatal(err)
	}
	if got := status(t, st, id); got != "discovered" {
		t.Fatalf("first walk on 15.8: status %q; want discovered", got)
	}
	failRow(t, st, id) // it still cannot be read
	if err := retryFailedRAWOnce(ctx, st, "15.8/2.4.0"); err != nil {
		t.Fatal(err)
	}
	if got := status(t, st, id); got != "failed" {
		t.Fatalf("second walk on 15.8: status %q; want failed (no retry)", got)
	}
	if err := retryFailedRAWOnce(ctx, st, "26.1/2.4.0"); err != nil {
		t.Fatal(err)
	}
	if got := status(t, st, id); got != "discovered" {
		t.Fatalf("first walk on 26.1: status %q; want discovered", got)
	}
}

func TestRawRetryEnvNamesMacOSAndBuild(t *testing.T) {
	env := rawRetryEnv()
	if env == "" || env[0] == '/' || env[len(env)-1] == '/' {
		t.Fatalf("rawRetryEnv = %q; want <macOS version>/<build version>", env)
	}
}
