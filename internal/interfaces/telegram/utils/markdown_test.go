package utils

import (
	"testing"
)

func TestEscapeMarkdownV2(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "escape underscores",
			input: "hello_world",
			want:  "hello\\_world",
		},
		{
			name:  "escape asterisks",
			input: "hello*world",
			want:  "hello\\*world",
		},
		{
			name:  "escape brackets",
			input: "[hello](world)",
			want:  "\\[hello\\]\\(world\\)",
		},
		{
			name:  "escape backticks",
			input: "`code`",
			want:  "\\`code\\`",
		},
		{
			name:  "escape dots",
			input: "file.txt",
			want:  "file\\.txt",
		},
		{
			name:  "escape hyphens",
			input: "hello-world",
			want:  "hello\\-world",
		},
		{
			name:  "escape plus",
			input: "1+1",
			want:  "1\\+1",
		},
		{
			name:  "escape equals",
			input: "a=b",
			want:  "a\\=b",
		},
		{
			name:  "escape pipe",
			input: "a|b",
			want:  "a\\|b",
		},
		{
			name:  "escape curly braces",
			input: "{hello}",
			want:  "\\{hello\\}",
		},
		{
			name:  "escape hash",
			input: "#heading",
			want:  "\\#heading",
		},
		{
			name:  "escape tilde",
			input: "~strikethrough~",
			want:  "\\~strikethrough\\~",
		},
		{
			name:  "escape greater than",
			input: "> quote",
			want:  "\\> quote",
		},
		{
			name:  "escape exclamation",
			input: "Hello!",
			want:  "Hello\\!",
		},
		{
			name:  "all special chars",
			input: "_*[]()~`>#+-=|{}.!",
			want:  "\\_\\*\\[\\]\\(\\)\\~\\`\\>\\#\\+\\-\\=\\|\\{\\}\\.\\!",
		},
		{
			name:  "plain text no escaping needed",
			input: "Hello World",
			want:  "Hello World",
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
		{
			name:  "multiple underscores",
			input: "one_two_three",
			want:  "one\\_two\\_three",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EscapeMarkdownV2(tt.input)
			if got != tt.want {
				t.Errorf("EscapeMarkdownV2(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
