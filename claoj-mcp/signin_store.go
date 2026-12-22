package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	// tokenTimeout is shorter than staleLock, so a lock in use never looks stale.
	tokenTimeout = 20 * time.Second
	staleLock    = 30 * time.Second
	lockWait     = 30 * time.Second
	lockPoll     = 50 * time.Millisecond
)

var errBadSignIn = errors.New("the saved sign-in cannot be read: " + signInAgain)

// savedTokens is the content of the sign-in file.
type savedTokens struct {
	Access    string    `json:"access_token"`
	Refresh   string    `json:"refresh_token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func fromOAuth(token *oauth2.Token) savedTokens {
	return savedTokens{Access: token.AccessToken, Refresh: token.RefreshToken, ExpiresAt: token.Expiry}
}

// signInFile is one file for each site address.
func signInFile(dir string, base *url.URL) string {
	return filepath.Join(dir, strings.ReplaceAll(strings.ToLower(base.Host), ":", "_")+".json")
}

func (s *savedSignIn) load() (savedTokens, error) {
	var saved savedTokens
	var data []byte
	err := retryBriefly(func() (err error) { data, err = os.ReadFile(s.path); return err })
	if errors.Is(err, fs.ErrNotExist) {
		return saved, errNotSignedIn
	}
	if err != nil {
		return saved, fmt.Errorf("the saved sign-in cannot be read: %w", err)
	}
	if json.Unmarshal(data, &saved) != nil || saved.Access == "" || saved.Refresh == "" {
		return saved, errBadSignIn
	}
	s.held.add(saved.Access, saved.Refresh)
	return saved, nil
}

// save replaces the file in one step, so a reader never sees half of it.
func (s *savedSignIn) save(saved savedTokens) error {
	s.held.add(saved.Access, saved.Refresh)
	data, err := json.Marshal(saved)
	if err != nil {
		return err
	}
	if err := s.makeFolder(); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(s.path), ".new-*") // CreateTemp makes it 0600
	if err != nil {
		return fmt.Errorf("the sign-in cannot be saved: %w", err)
	}
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = retryBriefly(func() error { return os.Rename(file.Name(), s.path) })
	}
	if err != nil {
		os.Remove(file.Name())
		return fmt.Errorf("the sign-in cannot be saved: %w", err)
	}
	return nil
}

func (s *savedSignIn) remove() error {
	return retryBriefly(func() error { return os.Remove(s.path) })
}

func (s *savedSignIn) makeFolder() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("the folder for the sign-in cannot be made: %w", err)
	}
	return nil
}

// locked runs change while no other claoj-mcp changes the file.
func (s *savedSignIn) locked(ctx context.Context, change func() error) error {
	if err := s.makeFolder(); err != nil {
		return err
	}
	lock := s.path + ".lock"
	ctx, cancel := context.WithTimeout(ctx, lockWait)
	defer cancel()
	for {
		file, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			file.Close()
			defer retryBriefly(func() error { return os.Remove(lock) })
			return change()
		}
		// Windows says "access denied" while a deleted lock is still going away.
		if !errors.Is(err, fs.ErrExist) && !errors.Is(err, fs.ErrPermission) {
			return fmt.Errorf("the saved sign-in cannot be locked: %w", err)
		}
		if info, statErr := os.Stat(lock); statErr == nil && time.Since(info.ModTime()) > staleLock {
			os.Remove(lock)
			continue
		}
		select {
		case <-time.After(lockPoll):
		case <-ctx.Done():
			return fmt.Errorf("another claoj-mcp keeps the saved sign-in busy (%s): %w", lock, ctx.Err())
		}
	}
}

// retryBriefly repeats a file operation that Windows refuses while another process
// has the file open.
func retryBriefly(do func() error) error {
	var err error
	for range 20 {
		if err = do(); err == nil || errors.Is(err, fs.ErrNotExist) {
			return err
		}
		time.Sleep(lockPoll)
	}
	return err
}
