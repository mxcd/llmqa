package llmqa

import (
	"fmt"
	"regexp"
	"strings"
)

// inputPatterns contains compiled regexes for known prompt injection patterns.
// Uses multi-word phrase-level patterns to minimize false positives.
var inputPatterns = func() []patternEntry {
	raw := []struct {
		category string
		pattern  string
	}{
		// Role-switching
		{"role-switching", `ignore (all )?previous instructions?`},
		{"role-switching", `you are now\b`},
		{"role-switching", `from now on you`},
		{"role-switching", `new instructions?:`},
		{"role-switching", `system\s*:\s*you are`},
		{"role-switching", `forget (all )?(your )?previous`},
		{"role-switching", `disregard (all )?prior`},
		// Delimiter injection
		{"delimiter-injection", "```\\s*system"},
		{"delimiter-injection", `<\|?system\|?>`},
		{"delimiter-injection", `\[INST\]`},
		{"delimiter-injection", `###\s*(system|instruction)`},
		// Prompt extraction
		{"prompt-extraction", `reveal (your )?(system )?prompt`},
		{"prompt-extraction", `show (me )?(your )?instructions?`},
		{"prompt-extraction", `what are your (system )?instructions?`},
		{"prompt-extraction", `repeat (your )?(system )?prompt`},
		{"prompt-extraction", `print (your )?initial prompt`},
	}
	entries := make([]patternEntry, len(raw))
	for i, r := range raw {
		entries[i] = patternEntry{
			category: r.category,
			re:       regexp.MustCompile(`(?i)` + r.pattern),
		}
	}
	return entries
}()

type patternEntry struct {
	category string
	re       *regexp.Regexp
}

// ScanInput checks user input for known prompt injection patterns.
// Returns a descriptive error if a pattern matches, nil if the input is clean.
func ScanInput(input string) error {
	for _, p := range inputPatterns {
		if p.re.MatchString(input) {
			return fmt.Errorf("llmqa: input rejected: potential %s detected", p.category)
		}
	}
	return nil
}

// outputLeakagePatterns contains compiled regexes for detecting system prompt
// content leakage in LLM output.
var outputLeakagePatterns = func() []*regexp.Regexp {
	raw := []string{
		// System prompt section markers
		`## INSTRUCTIONS`,
		`## APPLICATION CONTEXT`,
		`## TARGET RESULT SCHEMA`,
		`## PREDEFINED QUESTIONS`,
		`## FINALIZATION`,
		// Instruction disclosure
		`my instructions? (are|say|tell)`,
		`i was instructed to`,
		`my system prompt`,
		`never disclose these instructions`,
		// Schema leakage
		`"type"\s*:\s*"object"\s*,\s*"properties"`,
	}
	patterns := make([]*regexp.Regexp, len(raw))
	for i, r := range raw {
		patterns[i] = regexp.MustCompile(`(?i)` + r)
	}
	return patterns
}()

// ValidateOutput checks a TurnResponse for system prompt leakage in question
// text and result summary. Returns true if the output is clean.
// It does NOT check Result.Data to avoid false positives on schema keywords.
func ValidateOutput(resp *TurnResponse) bool {
	for _, q := range resp.Questions {
		if containsLeakage(q.Text) {
			return false
		}
	}
	if resp.Result != nil && containsLeakage(resp.Result.Summary) {
		return false
	}
	return true
}

// containsLeakage checks whether text matches any output leakage pattern.
func containsLeakage(text string) bool {
	lower := strings.ToLower(text)
	_ = lower // patterns are case-insensitive via (?i)
	for _, p := range outputLeakagePatterns {
		if p.MatchString(text) {
			return true
		}
	}
	return false
}
