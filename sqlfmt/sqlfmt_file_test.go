package sqlfmt

import (
	"os"
	"testing"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/formatters"
)

func TestFormatFile(t *testing.T) {
	options := formatters.DefaultOptions()
	tests := []struct {
		name     string
		filename string
		src      string
		want     string
		wantErr  bool
	}{
		{
			name:     "sample1",
			filename: "testdata/testing_gofile.go",
			want: `package testdata

import (
	"database/sql"
)

func sendSQL() int {
	var id int
	var db *sql.DB
	db.QueryRow(` + "`" + `
		SELECT
			ANY (
				SELECT
					xxx
				FROM xxx
			)
		FROM xxx
		WHERE xxx
		LIMIT xxx` + "`" + `).Scan(&id)
	return id
}
`,
			wantErr: false,
		},
		{
			name:     "sample2",
			filename: "testdata/testing_gofile_url_query.go",
			want: `package testdata

import (
	"net/url"
)

func parseQuery() int {
	u := url.Parse("https://example.org/?a=1&a=2&b=&=3&&&&")
	u.Query()
}
`,
			wantErr: false,
		},
		{
			name:     "context_and_const_query",
			filename: "inline_context.go",
			src: `package testdata

import (
	"context"
	"database/sql"
)

func fetchUser(ctx context.Context, db *sql.DB, id int64) {
	const query = ` + "`" + `select id, name from users where id = ? and deleted_at is null` + "`" + `
	db.QueryRowContext(ctx, query, id)
	db.ExecContext(ctx, ` + "`" + `update users set active = 1 where id = ?` + "`" + `, id)
}
`,
			want: `package testdata

import (
	"context"
	"database/sql"
)

func fetchUser(ctx context.Context, db *sql.DB, id int64) {
	const query = ` + "`" + `
		SELECT
			id,
			name
		FROM users
		WHERE id = ? AND deleted_at IS NULL` + "`" + `
	db.QueryRowContext(ctx, query, id)
	db.ExecContext(ctx, ` + "`" + `
		UPDATE users
		SET active = 1
		WHERE id = ?` + "`" + `, id)
}
`,
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var src []byte
			if tt.src != "" {
				src = []byte(tt.src)
			} else {
				var errRead error
				src, errRead = os.ReadFile(tt.filename)
				if errRead != nil {
					t.Errorf("FormatFile() error = %v", errRead)
					return
				}
			}

			got, err := FormatFile(tt.filename, src, options)
			if (err != nil) != tt.wantErr {
				t.Errorf("FormatFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if string(got) != tt.want {
				t.Errorf("FormatFile() error = \nwant %#v, \ngot  %#v", tt.want, string(got))
			}
		})
	}
}
