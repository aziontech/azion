package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aziontech/azion-cli/pkg/config"
)

// cursorFile holds the continuation tokens of `list storage object` in each
// profile's directory. It is separate from the settings file, whose single
// ContinuationToken the v4 command keeps using.
const cursorFile = "storage-v6-cursor.json"

var (
	// ErrNoListing is --next-page without an earlier listing of the same
	// bucket with the same options.
	ErrNoListing = errors.New("there is no earlier listing of this bucket with these options to continue; run the command without --next-page first")
	// ErrLastPage is --next-page after the last page was already shown.
	ErrLastPage = errors.New("the last page of this listing was already shown; run the command without --next-page to start over")
)

// cursorQuery is what a continuation token belongs to. A token is only valid
// for the listing that returned it, so it is kept per query and never sent
// with another one.
type cursorQuery struct {
	// Target is the account and endpoint the listing ran against
	// (registry.StorageV6Target): a cursor is never sent to another one,
	// even within the same profile.
	Target     string `json:"target"`
	Bucket     string `json:"bucket"`
	Prefix     string `json:"prefix"`
	FirstLevel bool   `json:"first_level"`
	PageSize   int64  `json:"page_size"`
}

func (q cursorQuery) key() string {
	b, _ := json.Marshal(q)
	return string(b)
}

// CursorStore keeps a continuation token per query. A query whose last page
// was shown is kept with an empty token, so --next-page can say so instead
// of starting over.
type CursorStore interface {
	// Load returns the token saved for the query, and whether there is one.
	Load(profile string, q cursorQuery) (token string, found bool, err error)
	// Save records the token the query returned; empty after the last page.
	Save(profile string, q cursorQuery, token string) error
}

// fileCursors is the CursorStore on disk.
type fileCursors struct {
	// dir returns the directory that holds the profiles.
	dir func() string
}

func newFileCursors() *fileCursors {
	return &fileCursors{dir: func() string { return config.Dir().Dir }}
}

func (s *fileCursors) path(profile string) string {
	if profile == "" {
		profile = "default"
	}
	return filepath.Join(s.dir(), profile, cursorFile)
}

func (s *fileCursors) read(profile string) (map[string]string, error) {
	data, err := os.ReadFile(s.path(profile))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	cursors := map[string]string{}
	if err := json.Unmarshal(data, &cursors); err != nil {
		return nil, fmt.Errorf("reading %s: %w", s.path(profile), err)
	}
	return cursors, nil
}

func (s *fileCursors) Load(profile string, q cursorQuery) (string, bool, error) {
	cursors, err := s.read(profile)
	if err != nil {
		return "", false, err
	}
	token, found := cursors[q.key()]
	return token, found, nil
}

func (s *fileCursors) Save(profile string, q cursorQuery, token string) error {
	cursors, err := s.read(profile)
	if err != nil {
		return err
	}
	cursors[q.key()] = token
	data, err := json.MarshalIndent(cursors, "", "  ")
	if err != nil {
		return err
	}
	path := s.path(profile)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// The tokens name the account's buckets and keys: readable by the owner
	// only.
	return os.WriteFile(path, data, 0o600)
}
