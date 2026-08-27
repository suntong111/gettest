package voice

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreLifecycleAndPersistence(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(filepath.Join(dir, "voice"), filepath.Join(dir, "voicefiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	item, err := store.Add("sample.pcm", bytes.NewReader([]byte{1, 2, 3, 4}), 1024)
	if err != nil {
		t.Fatal(err)
	}
	if item.Desc != "sample.pcm" || len(item.FileName) != 36 {
		t.Fatalf("unexpected item: %+v", item)
	}
	file, err := store.Open(item.FileName)
	if err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	reopened, err := NewStore(filepath.Join(dir, "voice"), filepath.Join(dir, "voicefiles.json"))
	if err != nil || len(reopened.List()) != 1 {
		t.Fatalf("metadata did not persist: err=%v list=%+v", err, reopened.List())
	}
	if err := reopened.Delete(item.FileName); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "voice", item.FileName)); !os.IsNotExist(err) {
		t.Fatalf("voice data still exists: %v", err)
	}
}

func TestStoreRejectsOversize(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(filepath.Join(dir, "voice"), filepath.Join(dir, "voicefiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Add("large.pcm", bytes.NewReader(make([]byte, 5)), 4); err == nil {
		t.Fatal("expected oversize error")
	}
}
