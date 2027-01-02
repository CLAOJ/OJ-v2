// Package sanitization provides HTML sanitization for user-generated content.
package sanitization

import (
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
)

var (
	// StrictPolicy - No HTML allowed, for plain text
	StrictPolicy = bluemonday.StrictPolicy()

	// UGCPolicy - Safe HTML for flat pages and organization descriptions
	// Allows basic formatting but no scripts or dangerous elements
	UGCPolicy = createUGCPolicy()

	// Content length limits
	MaxCommentLength = 10000
	MaxBlogLength    = 50000
	MaxTicketLength  = 5000
)

func createUGCPolicy() *bluemonday.Policy {
	policy := bluemonday.UGCPolicy()

	// Allow safe HTML elements for rich text
	policy.AllowElements(
		"p", "br", "strong", "b", "em", "i", "u", "s", "strike",
		"code", "pre", "blockquote",
		"ul", "ol", "li",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"a", "img",
		"table", "thead", "tbody", "tr", "th", "td",
		"div", "span", "hr",
	)

	// Allow specific attributes on safe elements
	policy.AllowAttrs("href").OnElements("a")
	policy.AllowAttrs("src", "alt", "title", "width", "height").OnElements("img")
	policy.AllowAttrs("class").OnElements("code", "pre", "span", "div")
	policy.AllowAttrs("target", "rel").OnElements("a")

	// Require rel="noopener noreferrer" on external links
	policy.RequireNoReferrerOnLinks(true)

	// Allow data URLs for images (for embedded images)
	policy.AllowDataURIImages()

	return policy
}

// textUnescaper leaves &lt; alone: without a "<", text can never become a tag.
var textUnescaper = strings.NewReplacer("&gt;", ">", "&#34;", `"`, "&#39;", "'", "&amp;", "&")

// sanitizeText runs policy over Markdown or plain text. bluemonday HTML-escapes
// all text, which breaks Markdown ("> quote" is stored as "&gt; quote"), so the
// harmless characters are restored, but only between tags: a restored quote
// inside an attribute could end it and open an event handler.
// shortcut: "<" stays escaped and "<word>" is dropped, even in code blocks;
// content that carries C++ code belongs in SanitizeProblemContent.
func sanitizeText(policy *bluemonday.Policy, input string) string {
	var out strings.Builder
	tokens := html.NewTokenizer(strings.NewReader(policy.Sanitize(strings.TrimSpace(input))))
	for {
		switch tokens.Next() {
		case html.ErrorToken: // end of input
			return out.String()
		case html.TextToken:
			out.WriteString(textUnescaper.Replace(string(tokens.Raw())))
		default:
			out.Write(tokens.Raw())
		}
	}
}

// SanitizeComment bounds comment Markdown. Like SanitizeProblemContent it is
// stored as written, so C++ code survives; claoj-web shows raw HTML in it as text.
func SanitizeComment(input string) string {
	// Enforce length limit
	if len(input) > MaxCommentLength {
		input = input[:MaxCommentLength]
	}
	return strings.TrimSpace(input)
}

// SanitizeBlogContent sanitizes flat pages and organization descriptions.
// Blog posts carry code and use SanitizeProblemContent.
func SanitizeBlogContent(input string) string {
	if len(input) > MaxBlogLength {
		input = input[:MaxBlogLength]
	}
	return sanitizeText(UGCPolicy, input)
}

// SanitizeBlogSummary sanitizes blog summary (stricter, no HTML)
func SanitizeBlogSummary(input string) string {
	if len(input) > 500 {
		input = input[:500]
	}
	return sanitizeText(StrictPolicy, input)
}

// SanitizeTicketBody bounds a ticket message, stored as written: it is only
// ever shown as plain text.
func SanitizeTicketBody(input string) string {
	if len(input) > MaxTicketLength {
		input = input[:MaxTicketLength]
	}
	return strings.TrimSpace(input)
}

// SanitizeTitle sanitizes titles (no HTML allowed)
func SanitizeTitle(input string) string {
	if r := []rune(input); len(r) > 200 { // characters: a cut inside one cannot be stored
		input = string(r[:200])
	}
	return sanitizeText(StrictPolicy, input)
}

// SanitizeProblemContent bounds problem statement / editorial / blog markdown.
// It is stored as written: an HTML sanitizer would escape `<` and `&`
// (breaking `$n < 2$` and code blocks) and eat `$a<b$` as a <b> tag.
// Raw HTML in it is sanitized where it is rendered (rehype-sanitize in
// claoj-web's Markdown/MathRenderer).
func SanitizeProblemContent(input string) string {
	if len(input) > 100000 {
		input = input[:100000]
	}
	return strings.TrimSpace(input)
}
