# go-sqlfmt-mariadb

## Description

`go-sqlfmt-mariadb` formats embedded SQL queries inside `.go` files (and raw SQL strings via its Go API) into a consistent, readable style tailored specifically for **MariaDB SQL**.

### MariaDB Support

Beyond standard SQL clauses, this fork adds support for MariaDB-specific syntax, keywords, functions, and data types:

- **Identifiers & Comments:** Backtick-quoted identifiers (`` `table`.`column` ``, including escaped `` `` ``), `#` single-line comments, `--`, `//`, and `/* ... */` block comments.
- **DML & Clauses:** `INSERT ... ON DUPLICATE KEY UPDATE`, `REPLACE INTO`, `INSERT ... RETURNING`, `STRAIGHT_JOIN`, `SQL_CALC_FOUND_ROWS`, `SQL_NO_CACHE`, `SQL_CACHE`, `HIGH_PRIORITY`, `LOW_PRIORITY`, `DELAYED`, `QUICK`, `IGNORE`, `USE`, and `LOCK IN SHARE MODE`.
- **Operators & Variables:** MariaDB NULL-safe equality (`<=>`), bitwise shifts (`<<`, `>>`), user variable assignments (`:=`), and compact `user@host` identifiers (`'app_user'@'localhost'`).
- **Functions & Types:** Built-in MariaDB JSON (`JSON_VALUE`, `JSON_EXTRACT`, `JSON_UNQUOTE`, `JSON_EXISTS`, etc.), date/time, string, crypto, window, and niladic functions (`CURRENT_TIMESTAMP`, `LOCALTIME`, etc.), plus MariaDB column types and attributes (`TINYINT`, `MEDIUMINT`, `BIGINT`, `LONGTEXT`, `LONGBLOB`, `DATETIME`, `ENUM`, `JSON`, `UUID`, `INET4`, `INET6`, `UNSIGNED`, `ZEROFILL`, `AUTO_INCREMENT`).

### Credits & History

This repository is a MariaDB-focused fork of [noneymous/go-sqlfmt](https://github.com/noneymous/go-sqlfmt), which cleaned up, simplified, and restructured the original codebase created by [kanmu/go-sqlfmt](https://github.com/kanmu/go-sqlfmt). Special thanks to both `noneymous` and `kanmu` for building and maintaining the foundation this project builds upon.

## Installation

Install the CLI binary:

```bash
go install [github.com/maia-xyz-br/go-sqlfmt-mariadb@latest](https://github.com/maia-xyz-br/go-sqlfmt-mariadb@latest)
```

Or add the library to your Go module:

```bash
go get [github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt](https://github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt)
```

## Example Usage (Go String)

```go
package main

import (
	"fmt"

	"[github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt](https://github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt)"
	"[github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/formatters](https://github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/formatters)"
)

func main() {
	sql := `
		insert into users (id, name, email, updated_at)
		values (1, 'Alice', 'alice@example.com', now())
		on duplicate key update name = values(name), email = values(email), updated_at = now()
	`

	formatted, err := sqlfmt.Format(sql, formatters.DefaultOptions())
	if err != nil {
		panic(err)
	}

	fmt.Println(formatted)
}
```

Output:

```sql
INSERT INTO users
  (id, name, email, updated_at)
VALUES
  (1, 'Alice', 'alice@example.com', NOW())
ON DUPLICATE KEY UPDATE
  name = VALUES(name),
  email = VALUES(email),
  updated_at = NOW()
```

## Example Usage (`.go` Files)

Format `.go` files or entire directories recursively:

```bash
# Print formatted Go source to stdout
go-sqlfmt-mariadb main.go

# Rewrite .go files in place
go-sqlfmt-mariadb -w ./internal/repository

# List .go files with unformatted SQL
go-sqlfmt-mariadb -l .
```

### CLI Flags

```text
  -l    list files whose formatting differs from sqlfmt's
  -d    display diffs instead of rewriting files
  -w    write result to (source) file instead of stdout
  -padding string
        define a string to use for left-padding the output
  -indent string
        define a string to use for indentation (default "  ")
  -newline string
        define a string to use for line breaks (default "\n")
  -whitespace string
        define a string to use as a whitespace between values (default " ")
```

### How `.go` File Formatting Works

When scanning `.go` files, `sqlfmt` inspects calls to **`QueryRow`**, **`Query`**, and **`Exec`** from `"database/sql"` and formats string literals passed as the first argument:

```go
func sendSQL(db *sql.DB) int {
	var id int
	db.QueryRow(`select id from users where status <=> null`).Scan(&id)
	return id
}
```

becomes:

```go
func sendSQL(db *sql.DB) int {
	var id int
	db.QueryRow(`SELECT
  id
FROM users
WHERE status <=> NULL`).Scan(&id)
	return id
}
```

## Contribution

Contributions and bug reports for additional MariaDB syntax and edge cases are welcome! Feel free to open an issue or submit a Pull Request.

## License

MIT