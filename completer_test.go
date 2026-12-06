package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewCompleter(t *testing.T) {
	c := newWordCompleter()

	type completion struct {
		head        string
		completions []string
		tail        string
	}

	tests := []struct {
		title    string
		line     string
		pos      int
		expected completion
	}{
		{
			"empty",
			"",
			0,
			completion{
				head:        "",
				completions: []string{},
				tail:        "",
			},
		},
		{
			"only partials",
			"toLow",
			5,
			completion{
				head:        "",
				completions: []string{"toLower"},
				tail:        "",
			},
		},
		{
			"cursor is not at the end",
			"toLow",
			1,
			completion{
				head:        "",
				completions: []string{"toLower"},
				tail:        "",
			},
		},
		{
			"two tokens",
			"if toLow",
			8,
			completion{
				head:        "if ",
				completions: []string{"toLower"},
				tail:        "",
			},
		},
		{
			"two tokens and cursor in the middle",
			"if toLow",
			3,
			completion{
				head:        "if ",
				completions: []string{"toLower"},
				tail:        "",
			},
		},
		{
			"cursor points non-function",
			"if toLow",
			0,
			completion{
				head:        "",
				completions: []string{},
				tail:        " toLow",
			},
		},
		{
			"many tokens (cursor at the end)",
			"1 | add toInt6",
			14,
			completion{
				head:        "1 | add ",
				completions: []string{"toInt64"},
				tail:        "",
			},
		},
		{
			"many tokens (cursor in the middle)",
			"1 | ad toInt64",
			4,
			completion{
				head:        "1 | ",
				completions: []string{"add", "add1f", "add1", "addf", "adler32Sum", "adler32sum"},
				tail:        " toInt64",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			head, completions, tail := c(tt.line, tt.pos)

			assert.Equal(t, tt.expected.head, head, "wrong head")
			assert.ElementsMatch(t, tt.expected.completions, completions, "wrong completions")
			assert.Equal(t, tt.expected.tail, tail, "wrong tail")
		})
	}
}

func allFuncNames() []string {
	names := []string{}
	for name := range funcMap() {
		names = append(names, name)
	}
	return names
}
