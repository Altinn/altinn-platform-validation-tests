// Package updatecheck finds out which commit a testudo release is built from.
//
// The releases testudo-latest and testudo-slim-latest have no version numbers.
// Every build moves their tag to the commit it was made from, so a binary from
// a release is the latest when it was built from the commit the tag points to
// now. GitHub is asked at most once in MaxAge: the answer is kept in a cache
// file in between.
package updatecheck

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const (
	// Repository is where testudo is released.
	Repository = "Altinn/altinn-platform-validation-tests"
	// DefaultAPIBaseURL is the GitHub REST API.
	DefaultAPIBaseURL = "https://api.github.com"
	// MaxAge is how long an answer is used before GitHub is asked again.
	MaxAge = time.Hour
)

// Release is the commit a release's tag points to.
type Release struct {
	Commit     string    `json:"commit,omitempty"`
	CommitTime time.Time `json:"commitTime,omitzero"`
}

// Checker asks GitHub which commit a release is built from.
type Checker struct {
	// Tag is the release, e.g. testudo-latest.
	Tag string
	// CacheFile keeps the last answer. Empty means no cache.
	CacheFile string
	// APIBaseURL is the GitHub API. Empty means DefaultAPIBaseURL.
	APIBaseURL string
	// HTTPClient makes the request. Nil means http.DefaultClient.
	HTTPClient *http.Client
	// Now gives the time. Nil means time.Now.
	Now func() time.Time
}

// cacheEntry is the cache file. An entry with no commit is a request that
// failed, kept so that testudo does not wait for an unreachable GitHub on
// every command.
type cacheEntry struct {
	Tag       string    `json:"tag"`
	CheckedAt time.Time `json:"checkedAt"`
	Release
}

// DefaultCacheFile is the cache file for tag in the user's cache folder, or
// empty when there is no cache folder.
func DefaultCacheFile(tag string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "testudo", "update-check-"+tag+".json")
}

// Latest returns the commit c.Tag points to, and false when it is not known.
// An answer in the cache file that is less than MaxAge old is used without
// asking GitHub. A request that fails is remembered for MaxAge too.
func (c Checker) Latest(ctx context.Context) (Release, bool) {
	now := c.now()
	if entry, ok := c.readCache(now); ok {
		return entry.Release, entry.Commit != ""
	}
	r, err := c.fetch(ctx)
	if err != nil {
		r = Release{}
	}
	c.writeCache(cacheEntry{Tag: c.Tag, CheckedAt: now, Release: r})
	return r, r.Commit != ""
}

// fetch asks GitHub for the commit the tag points to.
func (c Checker) fetch(ctx context.Context) (Release, error) {
	base := c.APIBaseURL
	if base == "" {
		base = DefaultAPIBaseURL
	}
	u := fmt.Sprintf("%s/repos/%s/commits/%s", base, Repository, url.PathEscape(c.Tag))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "testudo")

	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub answered %s", resp.Status)
	}

	var body struct {
		SHA    string `json:"sha"`
		Commit struct {
			Committer struct {
				Date time.Time `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Release{}, fmt.Errorf("read the answer from GitHub: %w", err)
	}
	if body.SHA == "" {
		return Release{}, fmt.Errorf("GitHub gave no commit for %s", c.Tag)
	}
	return Release{Commit: body.SHA, CommitTime: body.Commit.Committer.Date.UTC()}, nil
}

// readCache returns the cached answer for c.Tag when it is less than MaxAge
// old.
func (c Checker) readCache(now time.Time) (cacheEntry, bool) {
	if c.CacheFile == "" {
		return cacheEntry{}, false
	}
	b, err := os.ReadFile(c.CacheFile)
	if err != nil {
		return cacheEntry{}, false
	}
	var entry cacheEntry
	if err := json.Unmarshal(b, &entry); err != nil {
		return cacheEntry{}, false
	}
	age := now.Sub(entry.CheckedAt)
	if entry.Tag != c.Tag || age < 0 || age >= MaxAge {
		return cacheEntry{}, false
	}
	return entry, true
}

// writeCache keeps entry in the cache file. A cache that cannot be written
// only means that GitHub is asked again next time, so errors are ignored.
func (c Checker) writeCache(entry cacheEntry) {
	if c.CacheFile == "" {
		return
	}
	b, err := json.Marshal(entry)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(c.CacheFile), 0o755); err != nil {
		return
	}
	_ = os.WriteFile(c.CacheFile, b, 0o644)
}

func (c Checker) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}
