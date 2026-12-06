package resources

import (
	"errors"
	"strings"
)

// Profile is the front matter at the top of the CV markdown (the cvs table).
type Profile struct {
	Name     string
	Headline string
	About    string
	Email    string
	LinkedIn string
	GitHub   string
	Starters []string
}

// FirstName is used in copy like "Ask anything about Jane's work".
func (p Profile) FirstName() string {
	first, _, _ := strings.Cut(p.Name, " ")
	return first
}

// LastName is the rest of the name, set on its own line in the page header.
func (p Profile) LastName() string {
	_, rest, _ := strings.Cut(p.Name, " ")
	return rest
}

// ParseCV splits CV markdown into its front matter and the markdown body.
func ParseCV(file string) (Profile, string, error) {
	rest, ok := strings.CutPrefix(file, "---\n")
	if !ok {
		return Profile{}, "", errors.New("CV must start with a --- front matter block")
	}
	front, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return Profile{}, "", errors.New("CV front matter has no closing ---")
	}

	var p Profile
	fields := map[string]*string{
		"name": &p.Name, "headline": &p.Headline, "about": &p.About,
		"email": &p.Email, "linkedin": &p.LinkedIn, "github": &p.GitHub,
	}
	for _, line := range strings.Split(front, "\n") {
		key, value, _ := strings.Cut(line, ":")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if key == "starters" {
			for _, q := range strings.Split(value, "|") {
				if q = strings.TrimSpace(q); q != "" {
					p.Starters = append(p.Starters, q)
				}
			}
			continue
		}
		if field, ok := fields[key]; ok {
			*field = value
		}
	}

	if p.Name == "" || p.Email == "" {
		return Profile{}, "", errors.New("CV front matter needs at least name and email")
	}

	return p, strings.TrimSpace(body), nil
}
