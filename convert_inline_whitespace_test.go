package htmltomarkdown_test

import (
	"testing"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
)

// TestInlineWhitespaceCollapse tests that whitespace (spaces, tabs, newlines)
// inside inline HTML elements is correctly collapsed to a single space,
// according to the HTML/CSS standard (white-space: normal).
//
// This addresses the issue: https://github.com/anyproto/anytype-heart
// where newlines inside inline elements were preserved instead of being collapsed.
func TestInlineWhitespaceCollapse(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected string
	}{
		// <strong> element tests
		{
			desc:     "strong with newlines",
			input:    "<strong>000\n111\n222</strong>",
			expected: "**000 111 222**",
		},
		{
			desc:     "strong with newlines and indentation",
			input:    "<strong>000\n    111\n    222\n</strong>",
			expected: "**000 111 222**",
		},
		{
			desc: "strong with newlines in HTML structure",
			input: `<html>
    <body>
        <strong>000
            111
            222
        </strong>
    </body>
</html>`,
			expected: "**000 111 222**",
		},
		{
			desc:     "strong with multiple consecutive newlines",
			input:    "<strong>aaa\n\n\nbbb</strong>",
			expected: "**aaa bbb**",
		},
		{
			desc:     "strong with tabs",
			input:    "<strong>aaa\t\tbbb</strong>",
			expected: "**aaa bbb**",
		},
		{
			desc:     "strong with mixed whitespace",
			input:    "<strong>aaa \n\t bbb</strong>",
			expected: "**aaa bbb**",
		},

		// <em> element tests
		{
			desc:     "em with newlines",
			input:    "<em>italic\ntext\nhere</em>",
			expected: "*italic text here*",
		},
		{
			desc:     "em with indentation",
			input:    "<em>italic\n    text\n    here</em>",
			expected: "*italic text here*",
		},

		// <a> link tests
		{
			desc: "link with newlines",
			input: `<a href="https://example.com/">abc
def
hij</a>`,
			expected: "[abc def hij](https://example.com/)",
		},
		{
			desc: "link with newlines and indentation",
			input: `<a href="https://example.com/">abc
    def
    hij</a>`,
			expected: "[abc def hij](https://example.com/)",
		},

		// <code> inline element tests
		{
			desc:     "code with newlines",
			input:    "<code>code\ntext\nhere</code>",
			expected: "`code text here`",
		},
		{
			desc:     "code with tabs",
			input:    "<code>code\t\ttext</code>",
			expected: "`code text`",
		},

		// <b> element tests
		{
			desc:     "b with newlines",
			input:    "<b>bold\ntext</b>",
			expected: "**bold text**",
		},

		// <i> element tests
		{
			desc:     "i with newlines",
			input:    "<i>italic\ntext</i>",
			expected: "*italic text*",
		},

		// <span> element tests
		{
			desc:     "span with newlines",
			input:    "<span>span\ntext</span>",
			expected: "span text",
		},

		// Nested inline elements
		{
			desc:     "nested strong and em",
			input:    "<strong><em>bold\nitalic</em></strong>",
			expected: "***bold italic***",
		},
		{
			desc:     "link inside strong with newlines",
			input:    "<strong><a href=\"/url\">link\ntext</a></strong>",
			expected: "[**link text**](/url)",
		},

		// Combined tests with block elements
		{
			desc: "multiple inline elements with newlines",
			input: `<p>
    <strong>bold
    text</strong>
    and
    <em>italic
    text</em>
</p>`,
			expected: "**bold text** and *italic text*",
		},

		// Edge cases
		{
			desc:     "leading whitespace",
			input:    "<strong>\n    text</strong>",
			expected: "**text**",
		},
		{
			desc:     "trailing whitespace",
			input:    "<strong>text\n    </strong>",
			expected: "**text**",
		},
		{
			desc:     "only whitespace",
			input:    "<strong>\n    \n</strong>",
			expected: "",
		},
		{
			desc:     "single space preserved",
			input:    "<strong>a b</strong>",
			expected: "**a b**",
		},

		// Real-world example from the issue
		{
			desc: "real-world example from issue",
			input: `<html>
    <body>
        <strong>000
            111
            222
        </strong>

        <a href="https://example.com/">abc
            def
            hij</a>
    </body>
</html>`,
			expected: "**000 111 222** [abc def hij](https://example.com/)",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			output, err := htmltomarkdown.ConvertString(tc.input)
			if err != nil {
				t.Fatalf("ConvertString failed: %v", err)
			}

			if output != tc.expected {
				t.Errorf("\nInput:    %q\nExpected: %q\nGot:      %q", tc.input, tc.expected, output)
			}
		})
	}
}

// TestPreformattedWhitespacePreservation tests that whitespace is preserved
// inside preformatted elements like <pre>, as per HTML standard.
func TestPreformattedWhitespacePreservation(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc: "pre with newlines should preserve them",
			input: `<pre>line1
line2
line3</pre>`,
			expected: "```\nline1\nline2\nline3\n```",
		},
		{
			desc: "pre with indentation should preserve it",
			input: `<pre>    indented
    code</pre>`,
			expected: "```\n    indented\n    code\n```",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			output, err := htmltomarkdown.ConvertString(tc.input)
			if err != nil {
				t.Fatalf("ConvertString failed: %v", err)
			}

			if output != tc.expected {
				t.Errorf("\nInput:    %q\nExpected: %q\nGot:      %q", tc.input, tc.expected, output)
			}
		})
	}
}
