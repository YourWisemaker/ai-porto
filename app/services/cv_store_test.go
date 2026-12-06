package services

import (
	"context"
	"errors"
	"testing"
	"time"
)

const cvA = "---\nname: Jane Doe\nemail: jane@example.com\n---\n## Summary\n\nA."
const cvB = "---\nname: John Roe\nemail: john@example.com\n---\n## Summary\n\nB."

type fakeDB struct {
	markdown string
	err      error
	calls    int
}

func (f *fakeDB) fetch(context.Context) (string, error) {
	f.calls++
	return f.markdown, f.err
}

func TestCVStoreCachesUntilTTL(t *testing.T) {
	db := &fakeDB{markdown: cvA}
	clock := time.Unix(0, 0)
	store := NewCVStore(db.fetch, func() time.Time { return clock }, time.Minute, func(...any) {})

	cv, err := store.Current(context.Background())
	if err != nil || cv.Profile.Name != "Jane Doe" || cv.Body != "## Summary\n\nA." || len(cv.Page) == 0 {
		t.Fatalf("first load: %+v %v", cv, err)
	}

	db.markdown = cvB
	clock = clock.Add(30 * time.Second)
	if cv, _ := store.Current(context.Background()); cv.Profile.Name != "Jane Doe" || db.calls != 1 {
		t.Errorf("within TTL should use cache, got %q after %d fetches", cv.Profile.Name, db.calls)
	}

	clock = clock.Add(time.Minute)
	if cv, _ := store.Current(context.Background()); cv.Profile.Name != "John Roe" {
		t.Errorf("after TTL should reload, got %q", cv.Profile.Name)
	}
}

func TestCVStoreServesStaleOnReloadError(t *testing.T) {
	db := &fakeDB{markdown: cvA}
	clock := time.Unix(0, 0)
	store := NewCVStore(db.fetch, func() time.Time { return clock }, time.Minute, func(...any) {})
	if _, err := store.Current(context.Background()); err != nil {
		t.Fatal(err)
	}

	db.err = errors.New("db down")
	clock = clock.Add(2 * time.Minute)
	cv, err := store.Current(context.Background())
	if err != nil || cv.Profile.Name != "Jane Doe" {
		t.Errorf("should serve stale CV, got %+v %v", cv, err)
	}
}

func TestCVStoreErrorsWithoutCache(t *testing.T) {
	for name, db := range map[string]*fakeDB{
		"db error":     {err: ErrNoCV},
		"bad markdown": {markdown: "## no front matter"},
	} {
		store := NewCVStore(db.fetch, time.Now, time.Minute, func(...any) {})
		if _, err := store.Current(context.Background()); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
