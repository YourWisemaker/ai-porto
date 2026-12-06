// Package resources holds what the binary embeds (the page template) and turns
// a CV's markdown into the profile and page the site serves.
// Vercel ships only the binary, so nothing here is read from disk at runtime.
package resources

import (
	"bytes"
	_ "embed"
	"html/template"
)

//go:embed chat.html
var pageFile string

var page = template.Must(template.New("page").Parse(pageFile))

// RenderPage renders the chat page for the given person.
func RenderPage(me Profile) ([]byte, error) {
	var out bytes.Buffer
	if err := page.Execute(&out, me); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
