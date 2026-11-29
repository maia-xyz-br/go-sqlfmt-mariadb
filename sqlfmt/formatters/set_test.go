package formatters

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/lexer"
)

func TestFormatSet(t *testing.T) {
	options := DefaultOptions()
	tests := []struct {
		name        string
		tokenSource []Formatter
		want        string
	}{
		{
			name: "normal case",
			tokenSource: []Formatter{
				Token{Options: options, Token: lexer.Token{Type: lexer.SET, Value: "SET"}},
				Token{Options: options, Token: lexer.Token{Type: lexer.IDENT, Value: "something1"}},
				Token{Options: options, Token: lexer.Token{Type: lexer.IDENT, Value: "="}},
				Token{Options: options, Token: lexer.Token{Type: lexer.IDENT, Value: "?"}},
			},
			want: "\nSET\n  something1 = ?",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			el := &Set{Options: options, Elements: tt.tokenSource}

			_ = el.Format(buf, nil, 0)
			got := buf.String()
			if tt.want != got {
				t.Errorf("\n=======================\n=== WANT =============>\n%s\n=======================\n=== GOT ==============>\n%s\n=======================", tt.want, got)
			} else {
				fmt.Printf("%s\n%s\n", got, "========================================================================")
			}
		})
	}
}
