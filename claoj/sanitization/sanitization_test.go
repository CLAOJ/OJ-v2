package sanitization

import (
	"strings"
	"testing"
)

func TestSanitizeBlogContent(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "script tag removed",
			input: "<script>alert('xss')</script>",
		},
		{
			name:  "safe formatting allowed",
			input: "<p>This is <strong>bold</strong> and <em>italic</em></p>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeBlogContent(tt.input)

			// Check for dangerous patterns
			if strings.Contains(strings.ToLower(result), "<script>") {
				t.Errorf("SanitizeBlogContent() failed to remove script tag")
			}

			// Check length limit
			if len(result) > MaxBlogLength {
				t.Errorf("SanitizeBlogContent() result exceeds max length")
			}
		})
	}
}

func TestSanitizeTitle(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "HTML stripped from title",
			input: "<script>alert('xss')</script>Test Title",
		},
		{
			name:  "Long title truncated",
			input: strings.Repeat("a", 300),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SanitizeTitle(tt.input)

			// Titles should have no HTML
			if strings.Contains(result, "<") {
				t.Errorf("SanitizeTitle() should strip all HTML: got %q", result)
			}

			// Check length limit
			if len(result) > 200 {
				t.Errorf("SanitizeTitle() result exceeds max length")
			}
		})
	}
}

func TestSanitizeProblemContentKeepsMarkdown(t *testing.T) {
	in := `$1 \le n < 2 \cdot 10^5$, $a<b$, x && y`
	if got := SanitizeProblemContent("  " + in + "\n"); got != in {
		t.Errorf("SanitizeProblemContent() = %q, want %q", got, in)
	}
}

func TestSanitizeBlogContentKeepsMarkdown(t *testing.T) {
	for name, in := range map[string]string{
		"blockquote":         "> quote\n>\n> > nested\n\ntext",
		"quotes, link title": `He said "it's" [CLAOJ](https://claoj.edu.vn/?a=1&b=2 "title")`,
		"code block":         "```cpp\nif (a > b && c) puts(\"x\");\n```",
		"html in quote":      "> <strong>bold</strong> > text",
	} {
		t.Run(name, func(t *testing.T) {
			got := SanitizeBlogContent(in)
			if got != in {
				t.Errorf("SanitizeBlogContent() = %q, want %q", got, in)
			}
			if again := SanitizeBlogContent(got); again != got {
				t.Errorf("second save changed it: %q, want %q", again, got)
			}
		})
	}
}

// Restoring Markdown characters must never bring markup back to life.
func TestSanitizeUGCStillBlocksXSS(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		{"script tag", "> a<script>alert(1)</script>b", "> ab"},
		{"event handler", `<img src="x.png" onerror="alert(1)">`, `<img src="x.png">`},
		{"javascript link", `<a href="javascript:alert(1)">x</a>`, "x"},
		{"entity-encoded javascript link", `<a href="java&#115;cript:alert(1)">x</a>`, "x"},
		{"quotes inside an attribute stay escaped", `<img src="x.png" alt="&quot; onerror=&quot;alert(1)">`,
			`<img src="x.png" alt="&#34; onerror=&#34;alert(1)">`},
		{"tag end inside an attribute stays escaped", `<img src="x.png" alt="&quot;><script>alert(1)</script>">`,
			`<img src="x.png" alt="&#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;">`},
		{"tag glued together from pieces", "<<foo>script>alert(1)<</foo>/script>", "&lt;script>alert(1)&lt;/script>"},
		{"entities in a code block", "```\n&lt;script&gt;alert(1)&lt;/script&gt;\n```", "```\n&lt;script>alert(1)&lt;/script>\n```"},
		{"double-encoded entities decode once", "&amp;lt;script&amp;gt;", "&lt;script&gt;"},
		{"numeric entities", "&#60;script&#62;&#x3c;img onerror=x&#x3e;", "&lt;script>&lt;img onerror=x>"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := SanitizeBlogContent(tt.in); got != tt.want {
				t.Errorf("SanitizeBlogContent() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSanitizePlainTextKeepsPunctuation(t *testing.T) {
	in := `Tom & Jerry's "1 > 0"`
	if got := SanitizeBlogSummary("<b>" + in + "</b><script>x</script>"); got != in {
		t.Errorf("SanitizeBlogSummary() = %q, want %q", got, in)
	}
	if got := SanitizeTitle("<b>" + in + "</b><script>x</script>"); got != in {
		t.Errorf("SanitizeTitle() = %q, want %q", got, in)
	}
}

func TestCommentAndTicketKeepCode(t *testing.T) {
	in := "> quote\n\n```cpp\n#include <iostream>\nvector<int> v; if (a < b && c > d) puts(\"x\");\n```"
	for name, f := range map[string]struct {
		store func(string) string
		max   int
	}{"comment": {SanitizeComment, MaxCommentLength}, "ticket": {SanitizeTicketBody, MaxTicketLength}} {
		if got := f.store("  " + in + "\n"); got != in {
			t.Errorf("%s = %q, want %q", name, got, in)
		}
		if got := f.store(strings.Repeat("a", f.max+1)); len(got) != f.max {
			t.Errorf("%s: %d bytes stored, want %d", name, len(got), f.max)
		}
	}
}
