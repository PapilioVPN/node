package engines

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestOfflineAssetRequiresPinnedDigest(t *testing.T) {
	bundle := t.TempDir()
	const name = "installer.sh"
	contents := []byte("expected bytes")
	sum := sha256.Sum256(contents)
	spec := asset{size: int64(len(contents)), sha256: hex.EncodeToString(sum[:])}
	source := filepath.Join(bundle, name)

	if err := os.WriteFile(source, contents, 0600); err != nil {
		t.Fatal(err)
	}
	if err := spec.copy(t.Context(), http.DefaultClient, t.TempDir(), bundle, "", name); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("forged content"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := spec.copy(t.Context(), http.DefaultClient, t.TempDir(), bundle, "", name); err == nil {
		t.Fatal("accepted a replacement with the same size")
	}
}

func TestDownloadRetriesAnIncompleteTransfer(t *testing.T) {
	contents := []byte("complete asset")
	sum := sha256.Sum256(contents)
	spec := asset{size: int64(len(contents)), sha256: hex.EncodeToString(sum[:])}
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			_, _ = w.Write(contents[:4])
			return
		}
		_, _ = w.Write(contents)
	}))
	defer server.Close()

	dir := t.TempDir()
	if err := spec.fetch(t.Context(), server.Client(), dir, "", server.URL+"/", "release"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("got %d download attempts", calls.Load())
	}
	got, err := os.ReadFile(filepath.Join(dir, "release"))
	if err != nil || string(got) != string(contents) {
		t.Fatalf("downloaded %q: %v", got, err)
	}
}
