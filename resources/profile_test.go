package resources

import (
	"strings"
	"testing"
)

const sampleCV = "---\nname: Jane Q Doe\nemail: jane@example.com\ngithub: https://github.com/jane\nstarters: One? | Two? |\n---\n\n## Summary\n\nHi.\n"

func TestParseCV(t *testing.T) {
	p, body, err := ParseCV(sampleCV)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Jane Q Doe" || p.Email != "jane@example.com" || p.GitHub != "https://github.com/jane" {
		t.Errorf("fields: %+v", p)
	}
	if p.FirstName() != "Jane" || p.LastName() != "Q Doe" {
		t.Errorf("name split: %q %q", p.FirstName(), p.LastName())
	}
	if len(p.Starters) != 2 || p.Starters[1] != "Two?" {
		t.Errorf("starters: %q", p.Starters)
	}
	if body != "## Summary\n\nHi." {
		t.Errorf("body: %q", body)
	}
}

func TestParseCVRejectsMissingFields(t *testing.T) {
	for name, file := range map[string]string{
		"no front matter": "## Summary\n",
		"unclosed":        "---\nname: Jane\n",
		"no email":        "---\nname: Jane\n---\nbody",
	} {
		if _, _, err := ParseCV(file); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestRenderPage(t *testing.T) {
	p, _, err := ParseCV(sampleCV)
	if err != nil {
		t.Fatal(err)
	}
	page, err := RenderPage(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<span>Jane</span> <span>Q Doe</span>", "mailto:jane@example.com", "<button type=\"button\">Two?</button>"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("page missing %q", want)
		}
	}
}
