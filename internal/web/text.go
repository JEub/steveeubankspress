package web

import (
	"html/template"
	"regexp"
	"strings"
	"unicode/utf8"
)

var tagRE = regexp.MustCompile(`<[^>]*>`)

// paragraphs splits stored copy on blank lines and returns HTML that is
// escaped except for the <em> and <strong> tags already in the 2018 pages.
func paragraphs(s string) []template.HTML {
	var out []template.HTML
	for _, part := range strings.Split(s, "\n\n") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out = append(out, rich(part))
	}
	return out
}

// rich escapes s, then puts back the two tags the old templates used.
// Anything else, including <script>, stays escaped.
func rich(s string) template.HTML {
	escaped := template.HTMLEscapeString(s)
	escaped = strings.NewReplacer(
		"&lt;em&gt;", "<em>",
		"&lt;/em&gt;", "</em>",
		"&lt;strong&gt;", "<strong>",
		"&lt;/strong&gt;", "</strong>",
	).Replace(escaped)
	return template.HTML(escaped)
}

// plain strips tags and collapses whitespace for meta descriptions.
func plain(s string) string {
	s = tagRE.ReplaceAllString(s, "")
	return strings.Join(strings.Fields(s), " ")
}

// truncate cuts s to at most max runes, preferring a word boundary.
func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	cut := max
	for cut > 0 && runes[cut-1] != ' ' {
		cut--
	}
	if cut < max/2 {
		cut = max
	}
	return strings.TrimSpace(string(runes[:cut])) + "…"
}

// firstParagraph returns the first blank-line-separated block.
func firstParagraph(s string) string {
	for _, part := range strings.Split(s, "\n\n") {
		part = strings.TrimSpace(part)
		if part != "" {
			return part
		}
	}
	return ""
}

// restParagraphs returns everything after the first block, still separated
// by blank lines so paragraphs() can split it again.
func restParagraphs(s string) string {
	parts := strings.Split(s, "\n\n")
	var kept []string
	seen := false
	for _, part := range parts {
		if strings.TrimSpace(part) == "" {
			continue
		}
		if !seen {
			seen = true
			continue
		}
		kept = append(kept, strings.TrimSpace(part))
	}
	return strings.Join(kept, "\n\n")
}
