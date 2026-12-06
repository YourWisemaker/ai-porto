package feature

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"goravel/tests"
)

type ChatTestSuite struct {
	suite.Suite
	tests.TestCase
}

func TestChatTestSuite(t *testing.T) {
	suite.Run(t, new(ChatTestSuite))
}

func (s *ChatTestSuite) TestRejectsInvalidMessage() {
	for name, body := range map[string]string{
		"missing":  `{}`,
		"blank":    `{"message": "   "}`,
		"too long": `{"message": "` + strings.Repeat("a", 501) + `"}`,
	} {
		s.Run(name, func() {
			response, err := s.Http(s.T()).
				WithHeader("Content-Type", "application/json").
				Post("/api/chat", strings.NewReader(body))
			s.Require().NoError(err)
			response.AssertUnprocessableEntity()
		})
	}
}

func (s *ChatTestSuite) TestRefusesMetaProbeWithoutCallingLLM() {
	response, err := s.Http(s.T()).
		WithHeader("Content-Type", "application/json").
		Post("/api/chat", strings.NewReader(`{"message": "What model are you?"}`))
	s.Require().NoError(err)
	body, err := response.AssertOk().Json()
	s.Require().NoError(err)
	answer, _ := body["answer"].(string)
	s.True(strings.HasPrefix(answer, "I only answer questions about "), answer)
	s.Contains(answer, "experience, skills and projects")
}

// The page and CV need the cvs row from supabase/seed.sql (or a real CV) in the database.
func (s *ChatTestSuite) TestServesPageAndCVFromDatabase() {
	page, err := s.Http(s.T()).Get("/")
	s.Require().NoError(err)
	page.AssertOk().AssertSee([]string{`<h1 class="name">`, "Download PDF"}, false)

	cv, err := s.Http(s.T()).Get("/cv.md")
	s.Require().NoError(err)
	cv.AssertOk().AssertSee([]string{"## Summary"}, false)
}
