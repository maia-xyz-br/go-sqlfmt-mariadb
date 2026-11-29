package sqlfmt

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/formatters"
	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/lexer"
	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/parser"
)

// Format formats a SQL string using the provided formatting options
func Format(src string, options *formatters.Options) (string, error) {
	if options == nil {
		options = &formatters.Options{
			Padding:    "",
			Indent:     "  ",
			Newline:    "\n",
			Whitespace: " ",
		}
	}

	tokens, err := lexer.Tokenize(src)
	if err != nil {
		return "", err
	}

	tokensParsed, err := parser.Parse(tokens, options)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	for i, el := range tokensParsed {
		switch v := el.(type) {
		case formatters.Token:
			buf.WriteString(v.Value)
		case formatters.Formatter:
			if err := v.Format(&buf, tokensParsed, i); err != nil {
				return "", err
			}
		}
	}

	res := strings.Trim(buf.String(), options.Newline)
	if err := CompareSemantic(src, res); err != nil {
		return "", fmt.Errorf("formatted SQL diverged semantically: %w", err)
	}

	return res, nil
}

// CompareSemantic verifies that formatting did not alter non-whitespace, non-comment SQL tokens
func CompareSemantic(before, after string) error {
	cleanBefore := removeAllWhitespace(removeComments(before))
	cleanAfter := removeAllWhitespace(removeComments(after))

	if !strings.EqualFold(cleanBefore, cleanAfter) {
		return fmt.Errorf("before: %q, after: %q", cleanBefore, cleanAfter)
	}
	return nil
}

func removeAllWhitespace(str string) string {
	var b strings.Builder
	var quoteChar rune
	for _, c := range str {
		if quoteChar == 0 && (c == '\'' || c == '"' || c == '`') {
			quoteChar = c
			b.WriteRune(c)
			continue
		} else if quoteChar != 0 {
			if c == quoteChar {
				quoteChar = 0
			}
			b.WriteRune(c)
			continue
		}

		if c != ' ' && c != '\t' && c != '\n' && c != '\r' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

func removeComments(str string) string {
	var strNew strings.Builder
	var quoteChar rune
	var skipLine bool
	var skipBlock bool

	for i := 0; i < len(str); i++ {
		c := rune(str[i])

		if skipBlock {
			if c == '*' && i+1 < len(str) && str[i+1] == '/' {
				skipBlock = false
				i++
			}
			continue
		}

		if skipLine {
			if c == '\n' {
				skipLine = false
				strNew.WriteByte('\n')
			}
			continue
		}

		if quoteChar == 0 && (c == '\'' || c == '"' || c == '`') {
			quoteChar = c
			strNew.WriteByte(str[i])
			continue
		} else if quoteChar != 0 {
			if c == quoteChar {
				quoteChar = 0
			}
			strNew.WriteByte(str[i])
			continue
		}

		if c == '/' && i+1 < len(str) && str[i+1] == '*' {
			skipBlock = true
			i++
			continue
		}

		if c == '#' ||
			(c == '/' && i+1 < len(str) && str[i+1] == '/') ||
			(c == '-' && i+1 < len(str) && str[i+1] == '-') {
			skipLine = true
			continue
		}

		strNew.WriteByte(str[i])
	}
	return strNew.String()
}
