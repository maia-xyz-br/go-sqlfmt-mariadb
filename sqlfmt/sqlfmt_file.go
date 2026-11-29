package sqlfmt

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strconv"
	"strings"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/formatters"
)

// FormatFile formats SQL string literals in database/sql calls and SQL const/var declarations within a Go source file.
func FormatFile(filename string, src []byte, options *formatters.Options) ([]byte, error) {
	if options == nil {
		options = formatters.DefaultOptions()
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var firstErr error
	ast.Inspect(file, func(n ast.Node) bool {
		if firstErr != nil {
			return false
		}

		switch node := n.(type) {
		case *ast.CallExpr:
			sel, ok := node.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}

			var sqlArgIdx int
			switch sel.Sel.Name {
			case "QueryRow", "Query", "Exec", "Prepare":
				sqlArgIdx = 0
			case "QueryRowContext", "QueryContext", "ExecContext", "PrepareContext":
				sqlArgIdx = 1
			default:
				return true
			}

			if len(node.Args) <= sqlArgIdx {
				return true
			}

			lit, ok := node.Args[sqlArgIdx].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}

			if err := formatBasicLit(lit, options); err != nil {
				firstErr = err
				return false
			}

		case *ast.ValueSpec:
			for i, name := range node.Names {
				if i >= len(node.Values) {
					break
				}
				lower := strings.ToLower(name.Name)
				if !strings.Contains(lower, "query") && !strings.Contains(lower, "sql") {
					continue
				}
				lit, ok := node.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				if err := formatBasicLit(lit, options); err != nil {
					firstErr = err
					return false
				}
			}
		}

		return true
	})

	if firstErr != nil {
		return nil, firstErr
	}

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, file); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func formatBasicLit(lit *ast.BasicLit, options *formatters.Options) error {
	rawSQL, err := strconv.Unquote(lit.Value)
	if err != nil {
		return err
	}

	formatted, err := Format(rawSQL, options)
	if err != nil {
		return err
	}

	if strings.HasPrefix(lit.Value, "`") && !strings.Contains(formatted, "`") {
		lit.Value = "`" + options.Newline + formatted + "`"
	} else {
		lit.Value = strconv.Quote(formatted)
	}

	return nil
}
