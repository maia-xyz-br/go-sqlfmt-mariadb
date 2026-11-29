package formatters

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/lexer"
)

const maxOnDuplicateClausesPerLine = 2

// OnDuplicateKey formats MariaDB's ON DUPLICATE KEY UPDATE clause
type OnDuplicateKey struct {
	Elements    []Formatter
	IndentLevel int
	*Options
}

func (formatter *OnDuplicateKey) Format(buf *bytes.Buffer, parent []Formatter, parentIdx int) error {
	var INDENT = formatter.Indent
	var NEWLINE = formatter.Newline
	var WHITESPACE = formatter.Whitespace

	elements, err := processPunctuation(formatter.Elements, WHITESPACE)
	if err != nil {
		return err
	}

	clauses := 1
	for _, el := range elements {
		if t, ok := el.(Token); ok {
			switch t.Type {
			case lexer.COMMA:
				clauses++
			case lexer.COMMENT:
				clauses = 999
			}
		}
	}

	hasMany := clauses > maxOnDuplicateClausesPerLine
	var previousToken Token
	for i, el := range elements {
		if token, ok := el.(Token); ok {
			// Tokens 0..3 are ON, DUPLICATE, KEY, UPDATE
			switch {
			case i == 0 && token.Type == lexer.ON:
				fmt.Fprintf(buf, "%s%s%s", NEWLINE, strings.Repeat(INDENT, formatter.IndentLevel), token.Value)
			case i <= 3:
				fmt.Fprintf(buf, "%s%s", WHITESPACE, token.Value)
			case i == 4 && hasMany && token.Type != lexer.COMMENT:
				fmt.Fprintf(buf, "%s%s%s%s", NEWLINE, strings.Repeat(INDENT, formatter.IndentLevel), INDENT, token.Value)
			case token.Type == lexer.COMMA:
				buf.WriteString(token.Value)
			case previousToken.Type == lexer.COMMA && hasMany && token.Type != lexer.COMMENT:
				fmt.Fprintf(buf, "%s%s%s%s", NEWLINE, strings.Repeat(INDENT, formatter.IndentLevel), INDENT, token.Value)
			case previousToken.IsLineComment():
				fmt.Fprintf(buf, "%s%s%s%s", NEWLINE, strings.Repeat(INDENT, formatter.IndentLevel), INDENT, token.Value)
			default:
				fmt.Fprintf(buf, "%s%s", WHITESPACE, token.Value)
			}
		} else {
			if hasMany {
				el.AddIndent(1)
			}
			_ = el.Format(buf, elements, i)
		}

		if token, ok := el.(Token); ok {
			previousToken = token
		} else {
			previousToken = Token{}
		}
	}

	return nil
}

func (formatter *OnDuplicateKey) AddIndent(lev int) {
	formatter.IndentLevel += lev
	elements, err := processPunctuation(formatter.Elements, formatter.Whitespace)
	if err != nil {
		elements = formatter.Elements
	}
	for _, el := range elements {
		el.AddIndent(lev)
	}
}
