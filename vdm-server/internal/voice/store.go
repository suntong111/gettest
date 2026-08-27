package voice

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	// ErrNotFound is returned for an unknown generated file ID.
	ErrNotFound = errors.New("voice file not found")
	// ErrInvalidID is returned when a supplied ID could escape the voice directory.
	ErrInvalidID = errors.New("invalid voice file id")
)

// Store persists PCM bytes and a compact JSON metadata index.
type Store struct {
	mu       sync.RWMutex
	dir      string
	metaPath string
	files    map[string]File
}

// NewStore opens or creates a voice store without modifying unrelated paths.
func NewStore(dir, metaPath string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create voice directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(metaPath), 0o750); err != nil {
		return nil, fmt.Errorf("create metadata directory: %w", err)
	}
	s := &Store{dir: dir, metaPath: metaPath, files: make(map[string]File)}
	body, err := os.ReadFile(metaPath)
	if err == nil && len(body) > 0 {
		var list []File
		if err := json.Unmarshal(body, &list); err != nil {
			return nil, fmt.Errorf("decode voice metadata: %w", err)
		}
		for _, item := range list {
			s.files[item.FileName] = item
		}
	} else if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read voice metadata: %w", err)
	}
	return s, nil
}

// List returns deterministic metadata ordered by creation time then ID.
func (s *Store) List() []File {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]File, 0, len(s.files))
	for _, item := range s.files {
		list = append(list, item)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].CreateTime.Equal(list[j].CreateTime) {
			return list[i].FileName < list[j].FileName
		}
		return list[i].CreateTime.Before(list[j].CreateTime)
	})
	return list
}

// Add copies one PCM upload under a generated UUID-compatible ID.
func (s *Store) Add(originalName string, source io.Reader, maxBytes int64) (File, error) {
	name := strings.TrimSpace(filepath.Base(originalName))
	if name == "" || name == "." {
		return File{}, fmt.Errorf("invalid upload filename")
	}
	id, err := newID()
	if err != nil {
		return File{}, err
	}
	target := filepath.Join(s.dir, id)
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return File{}, fmt.Errorf("create voice data: %w", err)
	}
	written, copyErr := io.Copy(out, io.LimitReader(source, maxBytes+1))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil || written > maxBytes {
		_ = os.Remove(target)
		if written > maxBytes {
			return File{}, fmt.Errorf("file max %d bytes", maxBytes)
		}
		if copyErr != nil {
			return File{}, fmt.Errorf("save voice data: %w", copyErr)
		}
		return File{}, fmt.Errorf("close voice data: %w", closeErr)
	}
	item := File{FileName: id, Desc: name, CreateTime: time.Now().Truncate(time.Second)}
	s.mu.Lock()
	s.files[id] = item
	err = s.persistLocked()
	if err != nil {
		delete(s.files, id)
	}
	s.mu.Unlock()
	if err != nil {
		_ = os.Remove(target)
		return File{}, err
	}
	return item, nil
}

// Delete removes an uploaded file and its metadata by generated ID.
func (s *Store) Delete(id string) error {
	if !validID(id) {
		return ErrInvalidID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.files[id]; !ok {
		return ErrNotFound
	}
	if err := os.Remove(filepath.Join(s.dir, id)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete voice data: %w", err)
	}
	item := s.files[id]
	delete(s.files, id)
	if err := s.persistLocked(); err != nil {
		s.files[id] = item
		return err
	}
	return nil
}

// Open returns the PCM content for a generated ID.
func (s *Store) Open(id string) (*os.File, error) {
	if !validID(id) {
		return nil, ErrInvalidID
	}
	s.mu.RLock()
	_, ok := s.files[id]
	s.mu.RUnlock()
	if !ok {
		return nil, ErrNotFound
	}
	return os.Open(filepath.Join(s.dir, id))
}

func (s *Store) persistLocked() error {
	list := make([]File, 0, len(s.files))
	for _, item := range s.files {
		list = append(list, item)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].FileName < list[j].FileName })
	body, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return fmt.Errorf("encode voice metadata: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.metaPath), ".voicefiles-*.tmp")
	if err != nil {
		return fmt.Errorf("create metadata temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o640); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(body); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write voice metadata: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close voice metadata: %w", err)
	}
	if err := os.Rename(tmpName, s.metaPath); err != nil {
		return fmt.Errorf("replace voice metadata: %w", err)
	}
	return nil
}

func newID() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", fmt.Errorf("generate voice id: %w", err)
	}
	data[6] = (data[6] & 0x0f) | 0x40
	data[8] = (data[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(data[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32], nil
}

func validID(id string) bool {
	if len(id) != 36 || filepath.Base(id) != id {
		return false
	}
	for i, r := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}
