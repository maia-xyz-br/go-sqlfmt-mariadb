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

	srcLines := strings.Split(string(src), "\n")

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

			baseIndent := lineLeadingTabs(srcLines, fset.Position(lit.Pos()).Line)
			if err := formatBasicLit(lit, options, baseIndent); err != nil {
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
				baseIndent := lineLeadingTabs(srcLines, fset.Position(lit.Pos()).Line)
				if err := formatBasicLit(lit, options, baseIndent); err != nil {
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

func lineLeadingTabs(lines []string, lineNum int) string {
	if lineNum < 1 || lineNum > len(lines) {
		return ""
	}
	line := lines[lineNum-1]
	tabs := 0
	for tabs < len(line) && line[tabs] == '\t' {
		tabs++
	}
	return strings.Repeat("\t", tabs)
}

func formatBasicLit(lit *ast.BasicLit, options *formatters.Options, baseIndent string) error {
	rawSQL, err := strconv.Unquote(lit.Value)
	if err != nil {
		return err
	}

	tabOpts := *options
	tabOpts.Indent = "\t"

	formatted, err := Format(rawSQL, &tabOpts)
	if err != nil {
		return err
	}

	if strings.HasPrefix(lit.Value, "`") && !strings.Contains(formatted, "`") {
		blockIndent := baseIndent + "\t"
		sqlLines := strings.Split(formatted, "\n")
		for i, line := range sqlLines {
			if strings.TrimSpace(line) != "" {
				sqlLines[i] = blockIndent + line
			}
		}
		lit.Value = "`" + options.Newline + strings.Join(sqlLines, options.Newline) + "`"
	} else {
		lit.Value = strconv.Quote(formatted)
	}

	return nil
}
