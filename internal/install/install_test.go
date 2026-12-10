package install

import (
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func artifact(t *testing.T, dir, name string) Artifact {
	t.Helper()
	data := []byte("fixture for " + name)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return Artifact{Path: path, SHA256: sha256.Sum256(data)}
}

func TestInstallXray(t *testing.T) {
	dir := t.TempDir()
	node, engine := artifact(t, dir, "node-src"), artifact(t, dir, "engine-src")
	dest := filepath.Join(dir, "release")
	got, err := Xray(t.Context(), dest, node, engine)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]Artifact{got.Node: node, got.Engine: engine} {
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0700 || filepath.Dir(name) != filepath.Join(dest, "bin") {
			t.Fatalf("installed file %s has mode %v", name, info.Mode())
		}
		data, err := os.ReadFile(name)
		if err != nil || sha256.Sum256(data) != want.SHA256 {
			t.Fatalf("wrong installed content in %q: %v", name, err)
		}
	}
	if filepath.Base(got.Node) != "xray-node" || filepath.Base(got.Engine) != "xray" {
		t.Fatalf("unexpected paths: %+v", got)
	}
	if _, err := Xray(t.Context(), dest, engine, node); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("expected destination conflict, got %v", err)
	}
	data, err := os.ReadFile(got.Node)
	if err != nil || sha256.Sum256(data) != node.SHA256 {
		t.Fatal("conflicting install changed the installed file")
	}
}

func TestFailedInstallDoesNotPublish(t *testing.T) {
	dir := t.TempDir()
	node, engine := artifact(t, dir, "node-src"), artifact(t, dir, "engine-src")
	engine.SHA256[0] ^= 0xff
	dest := filepath.Join(dir, "release")
	if _, err := Xray(t.Context(), dest, node, engine); !errors.Is(err, ErrDigestMismatch) {
		t.Fatalf("expected digest rejection, got %v", err)
	}
	if _, err := os.Lstat(dest); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("failed install left a destination: %v", err)
	}
}

func TestConcurrentInstall(t *testing.T) {
	dir := t.TempDir()
	node, engine := artifact(t, dir, "node-src"), artifact(t, dir, "engine-src")
	dest := filepath.Join(dir, "release")
	errs := make(chan error, 2)
	var group sync.WaitGroup
	for range 2 {
		group.Go(func() {
			_, err := Xray(t.Context(), dest, node, engine)
			errs <- err
		})
	}
	group.Wait()
	close(errs)
	var success, rejected int
	for err := range errs {
		switch {
		case err == nil:
			success++
		case errors.Is(err, fs.ErrExist):
			rejected++
		default:
			t.Fatal(err)
		}
	}
	if success != 1 || rejected != 1 {
		t.Fatalf("success %d, rejected %d", success, rejected)
	}
}

func TestExistingSymlinkIsNotFollowed(t *testing.T) {
	dir := t.TempDir()
	node, engine := artifact(t, dir, "node-src"), artifact(t, dir, "engine-src")
	target := filepath.Join(dir, "existing")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "release")
	if err := os.Symlink(target, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := Xray(t.Context(), dest, node, engine); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("expected destination conflict, got %v", err)
	}
	items, err := os.ReadDir(target)
	if err != nil || len(items) != 0 {
		t.Fatalf("symlink target changed: %v, %v", items, err)
	}
}
