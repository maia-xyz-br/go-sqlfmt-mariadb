package formatters

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/lexer"
)

// Values group formatter
type Values struct {
	Elements    []Formatter
	IndentLevel int
	*Options    // Options used later to format element
}

// Format component accordingly with necessary indents, newlines,...
func (formatter *Values) Format(buf *bytes.Buffer, parent []Formatter, parentIdx int) error {

	// Prepare short variables for better visibility
	var INDENT = formatter.Indent
	var NEWLINE = formatter.Newline
	var WHITESPACE = formatter.Whitespace

	// Preprocess punctuation and enrich with surrounding information
	elements, err := processPunctuation(formatter.Elements, WHITESPACE)
	if err != nil {
		return err
	}

	// Iterate and write elements to the buffer. Recursively step into nested elements.
	var previousToken Token
	for i, el := range elements {

		// Write element or recursively call its Format function
		if token, ok := el.(Token); ok {
			formatter.WriteValues(buf, token, previousToken, formatter.IndentLevel)
			previousToken = token
		} else {
			if p, ok := el.(*Parenthesis); ok {
				hasSubquery := false
				for _, child := range p.Elements {
					if _, isSub := child.(*Subquery); isSub {
						hasSubquery = true
						break
					}
				}
				if !hasSubquery {
					buf.WriteString(NEWLINE + strings.Repeat(INDENT, formatter.IndentLevel+1))
					p.formatInlineRow(buf)
					previousToken = Token{}
					continue
				}
			}

			// Break parenthesis group (list of values) into new line
			switch v := el.(type) {
			case *Parenthesis:
				v.IsColumnArea = true
				v.PositionInParent = i
			}

			// Recursively format nested elements
			_ = el.Format(buf, elements, i)
			previousToken = Token{}
		}
	}

	// Return nil and continue with parent Formatter
	return nil
}

// AddIndent increments indentation level by the given amount
func (formatter *Values) AddIndent(lev int) {
	formatter.IndentLevel += lev

	// Preprocess punctuation and enrich with surrounding information
	elements, err := processPunctuation(formatter.Elements, formatter.Whitespace)
	if err != nil {
		elements = formatter.Elements
	}

	// Iterate and increase indent of child elements too
	for _, el := range elements {
		el.AddIndent(lev)
	}
}

func (formatter *Values) WriteValues(buf *bytes.Buffer, token Token, previousToken Token, indent int) {

	// Prepare short variables for better visibility
	var INDENT = formatter.Indent
	var NEWLINE = formatter.Newline
	var WHITESPACE = formatter.Whitespace

	// Any token following a line comment must start on a new line
	if previousToken.IsLineComment() {
		fmt.Fprintf(buf, "%s%s%s", NEWLINE, strings.Repeat(INDENT, indent), token.Value)
		return
	}

	switch {
	case token.ContinueNewline():
		fmt.Fprintf(buf, "%s%s%s", NEWLINE, strings.Repeat(INDENT, indent), token.Value)

	// Write value
	case token.Type == lexer.COMMA: // Write comma token without whitespace
		buf.WriteString(token.Value)
	default:
		fmt.Fprintf(buf, "%s%s", WHITESPACE, token.Value)
	}
}
