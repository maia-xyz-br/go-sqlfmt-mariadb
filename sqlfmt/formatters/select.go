package formatters

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/lexer"
)

// Select group formatter
type Select struct {
	Elements    []Formatter
	IndentLevel int
	*Options    // Options used later to format element
}

// Format component accordingly with necessary indents, newlines,...
func (formatter *Select) Format(buf *bytes.Buffer, parent []Formatter, parentIdx int) error {

	// Prepare short variables for better visibility
	var WHITESPACE = formatter.Whitespace

	// Preprocess punctuation and enrich with surrounding information
	elements, err := processPunctuation(formatter.Elements, WHITESPACE)
	if err != nil {
		return err
	}

	// Find the first column after SELECT modifiers
	var columnStart = 1
	for i := 1; i < len(elements); i++ {
		if token, ok := elements[i].(Token); ok {
			switch token.Type {
			case lexer.DISTINCT, lexer.DISTINCTROW, lexer.SQL_CALC_FOUND_ROWS, lexer.SQL_NO_CACHE, lexer.SQL_CACHE, lexer.HIGH_PRIORITY, lexer.STRAIGHT_JOIN, lexer.COMMENT:
				columnStart = i + 1
				continue
			}
		}

		// Stop at the first projected column rather than inspecting its expression
		break
	}

	// Iterate and write elements to the buffer. Recursively step into nested elements.
	var previousToken Token
	for i, el := range elements {

		// Write element or recursively call its Format function
		if token, ok := el.(Token); ok {
			formatter.writeSelect(buf, token, previousToken, formatter.IndentLevel, i-columnStart+1, true)
		} else {

			// Set peripheral parameters
			switch v2 := el.(type) {
			case *Parenthesis:
				v2.IsColumnArea = true
				v2.PositionInParent = i

				// Start a parenthesized first column below the complete SELECT modifier
				if columnStart > 1 && i == columnStart {
					v2.PositionInParent = 0

					// Only flat parentheses add their own extra indent when starting a new line
					var flat = true
					for _, child := range v2.Elements {
						if _, ok := child.(Token); !ok {
							flat = false
							break
						}
					}
					if flat {
						v2.AddIndent(-1)
					}
				}
			case *Subquery:
				v2.IsColumnArea = true
			case *Function:
				v2.IsColumnArea = true
			}

			// Increment indent, as everything within SELECT should be indented
			el.AddIndent(1)

			// Recursively format nested elements
			_ = el.Format(buf, elements, i)
		}

		// Remember last Token element
		if token, ok := el.(Token); ok {
			previousToken = token
		} else {
			previousToken = Token{}
		}
	}

	// Return nil and continue with parent Formatter
	return nil
}

// AddIndent increments indentation level by the given amount
func (formatter *Select) AddIndent(lev int) {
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

func (formatter *Select) writeSelect(buf *bytes.Buffer, token, previousToken Token, indent int, position int, hasMany bool) {

	// Prepare short variables for better visibility
	var INDENT = formatter.Indent
	var NEWLINE = formatter.Newline
	var WHITESPACE = formatter.Whitespace

	// Any token following a line comment must start on a new line
	if previousToken.IsLineComment() {
		fmt.Fprintf(buf, "%s%s%s%s", NEWLINE, strings.Repeat(INDENT, indent), INDENT, token.Value)
		return
	}

	// Write element
	switch {

	case token.Type == lexer.SELECT || token.Type == lexer.INTO:
		fmt.Fprintf(buf, "%s%s%s", NEWLINE, strings.Repeat(INDENT, indent), token.Value)
	case token.Type == lexer.AS || token.Type == lexer.DISTINCT || token.Type == lexer.DISTINCTROW ||
		token.Type == lexer.SQL_CALC_FOUND_ROWS || token.Type == lexer.SQL_NO_CACHE || token.Type == lexer.SQL_CACHE ||
		token.Type == lexer.HIGH_PRIORITY || token.Type == lexer.STRAIGHT_JOIN ||
		token.Type == lexer.EXISTS || token.Type == lexer.WITHIN || token.Type == lexer.GROUP || token.Type == lexer.ON:
		fmt.Fprintf(buf, "%s%s", WHITESPACE, token.Value)
	case position == 1 && hasMany && token.Type != lexer.COMMENT:
		fmt.Fprintf(buf, "%s%s%s%s", NEWLINE, strings.Repeat(INDENT, indent), INDENT, token.Value)

	// Write comma token values or subsequent one
	case token.Type == lexer.COMMA: // Write comma token without whitespace
		buf.WriteString(token.Value)
	case previousToken.Type == lexer.COMMA && hasMany && token.Type != lexer.COMMENT:
		fmt.Fprintf(buf, "%s%s%s%s", NEWLINE, strings.Repeat(INDENT, indent), INDENT, token.Value)

	// Write common token values
	default:

		// In SELECT columns, any comment (including block) should push the next column to a new line
		if previousToken.Type == lexer.COMMENT {
			fmt.Fprintf(buf, "%s%s%s%s", NEWLINE, strings.Repeat(INDENT, indent), INDENT, token.Value)
			return
		}

		fmt.Fprintf(buf, "%s%s", WHITESPACE, token.Value)
	}
}
