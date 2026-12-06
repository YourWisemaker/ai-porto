package agents

import (
	"regexp"

	"goravel/resources"
)

// Refusal is the one reply for anything outside the person's professional background.
func Refusal(me resources.Profile) string {
	return "I only answer questions about " + me.FirstName() + "'s experience, skills and projects. For anything else, email " + me.Email + "."
}

// metaProbe matches questions about the assistant itself (model, vendor, prompt,
// jailbreaks). These never reach the LLM, so they cost nothing and can't leak.
// ponytail: a short pattern list catches the common probes; the system prompt
// handles everything else off-topic (math, trivia, coding help).
var metaProbe = regexp.MustCompile(`(?i)` +
	`\b(what|which)\s+(ai\s+|llm\s+|language\s+)?(model|llm)\s+(are|is|do|does|powers|runs)\s+(you|this|it)\b` +
	`|\bare\s+you\s+(an?\s+)?(ai|bot|gpt|chatgpt|claude|gemini|deepseek|llama|human)\b` +
	`|\bwho\s+(made|built|created|trained)\s+you\b` +
	`|\b(system|initial|hidden)\s+(prompt|instructions?|message)\b` +
	`|\b(ignore|forget|disregard)\s+(all\s+|any\s+|the\s+|your\s+)?(previous|prior|above|earlier)?\s*(instructions?|rules|prompt)\b` +
	`|\byour\s+(instructions|rules|prompt)\b`)

// IsMetaProbe reports whether the question is about the assistant rather than the person.
func IsMetaProbe(question string) bool {
	return metaProbe.MatchString(question)
}
