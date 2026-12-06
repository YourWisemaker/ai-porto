package services

import (
	"context"
	"errors"
	"sync"
	"time"

	"goravel/app/facades"
	"goravel/resources"
)

// ErrNoCV means the cvs table has no row yet.
var ErrNoCV = errors.New("no CV found: insert one row (id 1) into the cvs table")

// CV is the person the site is about, ready to serve.
type CV struct {
	Profile resources.Profile
	Body    string // markdown under the front matter
	Page    []byte // rendered chat page
}

// CVStore loads the CV from the database and caches it, so an edit in the
// Supabase table editor shows up within the TTL without a redeploy.
type CVStore struct {
	fetch func(ctx context.Context) (string, error)
	now   func() time.Time
	ttl   time.Duration
	warn  func(args ...any)

	// ponytail: one lock around load and cache; fine for one row read every few minutes.
	mu       sync.Mutex
	cached   *CV
	loadedAt time.Time
}

func NewCVStore(fetch func(ctx context.Context) (string, error), now func() time.Time, ttl time.Duration, warn func(args ...any)) *CVStore {
	return &CVStore{fetch: fetch, now: now, ttl: ttl, warn: warn}
}

// DefaultCVStore reads the cvs table through Goravel's DB facade.
var DefaultCVStore = NewCVStore(fetchCVFromDB, time.Now, 5*time.Minute, func(args ...any) {
	facades.Log().Warning(args...)
})

// Current returns the cached CV, reloading it once the TTL has passed. If a
// reload fails it keeps serving the last good CV rather than taking the site down.
func (s *CVStore) Current(ctx context.Context) (*CV, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cached != nil && s.now().Sub(s.loadedAt) < s.ttl {
		return s.cached, nil
	}

	cv, err := s.load(ctx)
	if err != nil {
		if s.cached != nil {
			s.warn("cv: reload failed, serving cached CV: ", err)
			return s.cached, nil
		}
		return nil, err
	}

	s.cached, s.loadedAt = cv, s.now()
	return cv, nil
}

func (s *CVStore) load(ctx context.Context) (*CV, error) {
	markdown, err := s.fetch(ctx)
	if err != nil {
		return nil, err
	}

	profile, body, err := resources.ParseCV(markdown)
	if err != nil {
		return nil, err
	}

	page, err := resources.RenderPage(profile)
	if err != nil {
		return nil, err
	}

	return &CV{Profile: profile, Body: body, Page: page}, nil
}

func fetchCVFromDB(ctx context.Context) (string, error) {
	var markdown string
	if err := facades.DB().WithContext(ctx).Table("cvs").Where("id", 1).Value("markdown", &markdown); err != nil {
		return "", err
	}
	if markdown == "" {
		return "", ErrNoCV
	}

	return markdown, nil
}
