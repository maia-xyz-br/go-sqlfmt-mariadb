package lexer

import (
	"bufio"
	"fmt"
	"strings"
)

// Token is a token struct
type Token struct {
	Type  TokenType
	Value string
}

// TokenType is an alias representing a kind of token
type TokenType int

// Token types
const (
	EOF TokenType = 1 + iota // eof
	WHITESPACE
	NEWLINE
	TAB
	COMMA
	COLON
	COMMENT
	FUNCTION
	FUNCTIONKEYWORD
	STARTPARENTHESIS
	ENDPARENTHESIS
	STARTBRACKET
	ENDBRACKET
	STARTBRACE
	ENDBRACE
	COMPARATOR
	SURROUNDING
	TYPE
	IDENT  // field or table name
	STRING // values surrounded with single quotes
	UNION
	SELECT
	DISTINCT
	AS
	JOIN
	LEFT
	RIGHT
	INNER
	OUTER
	ON
	FROM
	WHERE
	EXISTS
	HAVING
	AND
	OR
	IN
	BETWEEN
	ANY
	ALL
	IS
	LIKE
	IF
	NOT
	NULL
	CASE
	WHEN
	THEN
	ELSE
	END
	ORDER
	GROUP
	BY
	DESC
	ASC
	LIMIT
	OVER
	RETURNING
	INSERT
	INTO
	UPDATE
	SET
	ALTER
	ADD
	RENAME
	MODIFY
	COLUMN
	TABLE
	DATABASE
	TO
	DELETE
	DROP
	CREATE
	VALUES
	FOR
	DISTINCTROW
	WITHIN
	COLLATE
	INTERSECT
	EXCEPT
	OFFSET
	FETCH
	FIRST
	ROWS
	USING
	NATURAL
	CROSS
	TIME
	LOCK
	WITH
	PRIMARY
	KEY

	SHOW
	BEGIN
	SAVEPOINT
	RELEASE
	ROLLBACK
	COMMIT
	ANALYZE
	EXPLAIN
	DEALLOCATE
	GRANT
	REVOKE
	DECLARE
	CLOSE

	REPLACE
	IGNORE
	DUPLICATE
	USE
	STRAIGHT_JOIN
	SQL_CALC_FOUND_ROWS
	SQL_NO_CACHE
	SQL_CACHE
	HIGH_PRIORITY
	LOW_PRIORITY
	DELAYED
	QUICK
	SHARE
	MODE
	UNSIGNED
	ZEROFILL
	AUTO_INCREMENT
)

// Define end keywords for each clause segment
var (
	EndOfInsert      = []TokenType{SET, VALUES, SELECT, EOF}
	EndOfValues      = []TokenType{UPDATE, RETURNING, ON, EOF}
	EndOfSet         = []TokenType{FROM, WHERE, RETURNING, ON, EOF}
	EndOfReplace     = []TokenType{SET, VALUES, SELECT, EOF}
	EndOfUse         = []TokenType{EOF}
	EndOfSelect      = []TokenType{FROM, UNION, WHERE, ENDPARENTHESIS, EOF}
	EndOfCase        = []TokenType{END, EOF}
	EndOfFrom        = []TokenType{WHERE, INNER, OUTER, LEFT, RIGHT, JOIN, NATURAL, CROSS, STRAIGHT_JOIN, ORDER, GROUP, UNION, OFFSET, LIMIT, FETCH, EXCEPT, INTERSECT, ENDPARENTHESIS, EOF}
	EndOfJoin        = []TokenType{WHERE, ORDER, GROUP, LIMIT, OFFSET, FETCH, LEFT, RIGHT, INNER, OUTER, NATURAL, CROSS, STRAIGHT_JOIN, UNION, EXCEPT, INTERSECT, ENDPARENTHESIS, EOF}
	EndOfWhere       = []TokenType{GROUP, ORDER, LIMIT, OFFSET, FETCH, UNION, EXCEPT, INTERSECT, RETURNING, ENDPARENTHESIS, EOF}
	EndOfAnd         = []TokenType{GROUP, ORDER, LIMIT, OFFSET, FETCH, UNION, EXCEPT, INTERSECT, AND, OR, ENDPARENTHESIS, EOF}
	EndOfOr          = []TokenType{GROUP, ORDER, LIMIT, OFFSET, FETCH, UNION, EXCEPT, INTERSECT, AND, OR, ENDPARENTHESIS, EOF}
	EndOfGroupBy     = []TokenType{ORDER, LIMIT, FETCH, OFFSET, UNION, EXCEPT, INTERSECT, HAVING, ENDPARENTHESIS, EOF}
	EndOfHaving      = []TokenType{LIMIT, OFFSET, FETCH, ORDER, UNION, EXCEPT, INTERSECT, ENDPARENTHESIS, EOF}
	EndOfOrderBy     = []TokenType{LIMIT, FETCH, OFFSET, UNION, EXCEPT, INTERSECT, ENDPARENTHESIS, EOF}
	EndOfLimitClause = []TokenType{UNION, EXCEPT, INTERSECT, ENDPARENTHESIS, EOF}
	EndOfParenthesis = []TokenType{ENDPARENTHESIS, EOF}
	EndOfTieClause   = []TokenType{SELECT, STARTPARENTHESIS, EOF}
	EndOfUpdate      = []TokenType{WHERE, SET, RETURNING, EOF}
	EndOfReturning   = []TokenType{EOF}
	EndOfCreate      = []TokenType{ENDPARENTHESIS, EOF}
	EndOfAlter       = []TokenType{ENDPARENTHESIS, EOF}
	EndOfAdd         = []TokenType{ENDPARENTHESIS, EOF}
	EndOfDelete      = []TokenType{ENDPARENTHESIS, EOF}
	EndOfDrop        = []TokenType{ENDPARENTHESIS, EOF}
	EndOfType        = []TokenType{ENDPARENTHESIS, EOF}
	EndOfLock        = []TokenType{EOF}
	EndOfWith        = []TokenType{ENDPARENTHESIS, EOF}
	EndOfFunction    = []TokenType{ENDPARENTHESIS, EOF}
	EndOfShow        = []TokenType{ENDPARENTHESIS, EOF}
	EndOfBegin       = []TokenType{ENDPARENTHESIS, EOF}
	EndOfSavepoint   = []TokenType{ENDPARENTHESIS, EOF}
	EndOfRollback    = []TokenType{ENDPARENTHESIS, EOF}
	EndOfCommit      = []TokenType{ENDPARENTHESIS, EOF}
	EndOfAnalyze     = []TokenType{ENDPARENTHESIS, EOF}
	EndOfExplain     = []TokenType{SELECT, INSERT, UPDATE, DELETE, VALUES, WITH, EOF}
	EndOfDeallocate  = []TokenType{ENDPARENTHESIS, EOF}
	EndOfGrant       = []TokenType{ENDPARENTHESIS, EOF}
	EndOfRevoke      = []TokenType{ENDPARENTHESIS, EOF}
	EndOfDeclare     = []TokenType{SELECT, VALUES, EOF}
	EndOfClose       = []TokenType{EOF}
	EndOfComment     []TokenType // Empty slice means anything is end token
)

// Define keywords indicating certain segment groups
var (
	TokenTypesOfGroupMaker  = []TokenType{SELECT, CASE, FROM, WHERE, ORDER, GROUP, LIMIT, AND, OR, HAVING, UNION, EXCEPT, INTERSECT, FUNCTION, STARTPARENTHESIS, TYPE, WITH}
	TokenTypesOfJoinMaker   = []TokenType{JOIN, INNER, OUTER, LEFT, RIGHT, NATURAL, CROSS, STRAIGHT_JOIN}
	TokenTypesOfTieClause   = []TokenType{UNION, INTERSECT, EXCEPT}
	TokenTypesOfLimitClause = []TokenType{LIMIT, FETCH, OFFSET}
)

var keywordMap = map[string]TokenType{
	"SELECT":              SELECT,
	"FROM":                FROM,
	"WHERE":               WHERE,
	"CASE":                CASE,
	"ORDER":               ORDER,
	"BY":                  BY,
	"AS":                  AS,
	"JOIN":                JOIN,
	"LEFT":                LEFT,
	"RIGHT":               RIGHT,
	"INNER":               INNER,
	"OUTER":               OUTER,
	"ON":                  ON,
	"WHEN":                WHEN,
	"END":                 END,
	"GROUP":               GROUP,
	"DESC":                DESC,
	"ASC":                 ASC,
	"LIMIT":               LIMIT,
	"OVER":                OVER,
	"AND":                 AND,
	"OR":                  OR,
	"IN":                  IN,
	"ANY":                 ANY,
	"IS":                  IS,
	"IF":                  IF,
	"NOT":                 NOT,
	"NULL":                NULL,
	"DISTINCT":            DISTINCT,
	"LIKE":                LIKE,
	"BETWEEN":             BETWEEN,
	"UNION":               UNION,
	"ALL":                 ALL,
	"HAVING":              HAVING,
	"EXISTS":              EXISTS,
	"UPDATE":              UPDATE,
	"SET":                 SET,
	"RETURNING":           RETURNING,
	"CREATE":              CREATE,
	"ALTER":               ALTER,
	"ADD":                 ADD,
	"RENAME":              RENAME,
	"MODIFY":              MODIFY,
	"COLUMN":              COLUMN,
	"TABLE":               TABLE,
	"DATABASE":            DATABASE,
	"TO":                  TO,
	"DROP":                DROP,
	"DELETE":              DELETE,
	"INSERT":              INSERT,
	"INTO":                INTO,
	"VALUES":              VALUES,
	"FOR":                 FOR,
	"THEN":                THEN,
	"ELSE":                ELSE,
	"DISTINCTROW":         DISTINCTROW,
	"WITHIN":              WITHIN,
	"COLLATE":             COLLATE,
	"INTERSECT":           INTERSECT,
	"EXCEPT":              EXCEPT,
	"OFFSET":              OFFSET,
	"FETCH":               FETCH,
	"FIRST":               FIRST,
	"ROWS":                ROWS,
	"USING":               USING,
	"NATURAL":             NATURAL,
	"CROSS":               CROSS,
	"LOCK":                LOCK,
	"WITH":                WITH,
	"PRIMARY":             PRIMARY,
	"KEY":                 KEY,
	"REPLACE":             REPLACE,
	"IGNORE":              IGNORE,
	"DUPLICATE":           DUPLICATE,
	"USE":                 USE,
	"STRAIGHT_JOIN":       STRAIGHT_JOIN,
	"SQL_CALC_FOUND_ROWS": SQL_CALC_FOUND_ROWS,
	"SQL_NO_CACHE":        SQL_NO_CACHE,
	"SQL_CACHE":           SQL_CACHE,
	"HIGH_PRIORITY":       HIGH_PRIORITY,
	"LOW_PRIORITY":        LOW_PRIORITY,
	"DELAYED":             DELAYED,
	"QUICK":               QUICK,
	"SHARE":               SHARE,
	"MODE":                MODE,
	"UNSIGNED":            UNSIGNED,
	"ZEROFILL":            ZEROFILL,
	"AUTO_INCREMENT":      AUTO_INCREMENT,

	/*
	 * MariaDB / ANSI Data types
	 */
	"TINYINT":    TYPE,
	"SMALLINT":   TYPE,
	"MEDIUMINT":  TYPE,
	"INT":        TYPE,
	"INTEGER":    TYPE,
	"BIGINT":     TYPE,
	"DECIMAL":    TYPE,
	"DEC":        TYPE,
	"NUMERIC":    TYPE,
	"FLOAT":      TYPE,
	"DOUBLE":     TYPE,
	"BIT":        TYPE,
	"BOOLEAN":    TYPE,
	"CHAR":       TYPE,
	"VARCHAR":    TYPE,
	"TINYTEXT":   TYPE,
	"TEXT":       TYPE,
	"MEDIUMTEXT": TYPE,
	"LONGTEXT":   TYPE,
	"BINARY":     TYPE,
	"VARBINARY":  TYPE,
	"TINYBLOB":   TYPE,
	"BLOB":       TYPE,
	"MEDIUMBLOB": TYPE,
	"LONGBLOB":   TYPE,
	"DATE":       TYPE,
	"TIME":       TYPE,
	"DATETIME":   TYPE,
	"TIMESTAMP":  TYPE,
	"YEAR":       TYPE,
	"ENUM":       TYPE,
	"JSON":       TYPE,
	"UUID":       TYPE,
	"INET4":      TYPE,
	"INET6":      TYPE,
	"SECOND":     TYPE,
	"INTERVAL":   TYPE,

	/*
	 * Control & administrative statements
	 */
	"SHOW":       SHOW,
	"BEGIN":      BEGIN,
	"SAVEPOINT":  SAVEPOINT,
	"RELEASE":    RELEASE,
	"ROLLBACK":   ROLLBACK,
	"COMMIT":     COMMIT,
	"ANALYZE":    ANALYZE,
	"EXPLAIN":    EXPLAIN,
	"DEALLOCATE": DEALLOCATE,
	"GRANT":      GRANT,
	"REVOKE":     REVOKE,
	"DECLARE":    DECLARE,
	"CLOSE":      CLOSE,

	/*
	 * Niladic (parenthesis-less) MariaDB / SQL functions
	 */
	"LOCALTIME":         FUNCTIONKEYWORD,
	"LOCALTIMESTAMP":    FUNCTIONKEYWORD,
	"CURRENT_DATE":      FUNCTIONKEYWORD,
	"CURRENT_TIME":      FUNCTIONKEYWORD,
	"CURRENT_TIMESTAMP": FUNCTIONKEYWORD,
	"CURRENT_USER":      FUNCTIONKEYWORD,
	"SESSION_USER":      FUNCTIONKEYWORD,
	"SYSTEM_USER":       FUNCTIONKEYWORD,
	"USER":              FUNCTIONKEYWORD,
}

var functionMap = map[string]TokenType{
	/*
	 * String functions
	 */
	"ASCII":            FUNCTION,
	"BIN":              FUNCTION,
	"BIT_LENGTH":       FUNCTION,
	"CHAR":             FUNCTION,
	"CHAR_LENGTH":      FUNCTION,
	"CHARACTER_LENGTH": FUNCTION,
	"CONCAT":           FUNCTION,
	"CONCAT_WS":        FUNCTION,
	"ELT":              FUNCTION,
	"EXPORT_SET":       FUNCTION,
	"FIELD":            FUNCTION,
	"FIND_IN_SET":      FUNCTION,
	"FORMAT":           FUNCTION,
	"FROM_BASE64":      FUNCTION,
	"HEX":              FUNCTION,
	"INSERT":           FUNCTION,
	"INSTR":            FUNCTION,
	"LCASE":            FUNCTION,
	"LEFT":             FUNCTION,
	"LENGTH":           FUNCTION,
	"LOAD_FILE":        FUNCTION,
	"LOCATE":           FUNCTION,
	"LOWER":            FUNCTION,
	"LPAD":             FUNCTION,
	"LTRIM":            FUNCTION,
	"MAKE_SET":         FUNCTION,
	"MID":              FUNCTION,
	"OCT":              FUNCTION,
	"OCTET_LENGTH":     FUNCTION,
	"ORD":              FUNCTION,
	"POSITION":         FUNCTION,
	"QUOTE":            FUNCTION,
	"REGEXP_INSTR":     FUNCTION,
	"REGEXP_REPLACE":   FUNCTION,
	"REGEXP_SUBSTR":    FUNCTION,
	"REPEAT":           FUNCTION,
	"REPLACE":          FUNCTION,
	"REVERSE":          FUNCTION,
	"RIGHT":            FUNCTION,
	"RPAD":             FUNCTION,
	"RTRIM":            FUNCTION,
	"SOUNDEX":          FUNCTION,
	"SPACE":            FUNCTION,
	"STRCMP":           FUNCTION,
	"SUBSTR":           FUNCTION,
	"SUBSTRING":        FUNCTION,
	"SUBSTRING_INDEX":  FUNCTION,
	"TO_BASE64":        FUNCTION,
	"TRIM":             FUNCTION,
	"UCASE":            FUNCTION,
	"UNHEX":            FUNCTION,
	"UPPER":            FUNCTION,

	/*
	 * Numeric & math functions
	 */
	"ABS":      FUNCTION,
	"ACOS":     FUNCTION,
	"ASIN":     FUNCTION,
	"ATAN":     FUNCTION,
	"ATAN2":    FUNCTION,
	"CEIL":     FUNCTION,
	"CEILING":  FUNCTION,
	"CONV":     FUNCTION,
	"COS":      FUNCTION,
	"COT":      FUNCTION,
	"CRC32":    FUNCTION,
	"DEGREES":  FUNCTION,
	"EXP":      FUNCTION,
	"FLOOR":    FUNCTION,
	"GREATEST": FUNCTION,
	"LEAST":    FUNCTION,
	"LN":       FUNCTION,
	"LOG":      FUNCTION,
	"LOG2":     FUNCTION,
	"LOG10":    FUNCTION,
	"MOD":      FUNCTION,
	"PI":       FUNCTION,
	"POW":      FUNCTION,
	"POWER":    FUNCTION,
	"RADIANS":  FUNCTION,
	"RAND":     FUNCTION,
	"ROUND":    FUNCTION,
	"SIGN":     FUNCTION,
	"SIN":      FUNCTION,
	"SQRT":     FUNCTION,
	"TAN":      FUNCTION,
	"TRUNCATE": FUNCTION,

	/*
	 * Date & time functions
	 */
	"ADDDATE":           FUNCTION,
	"ADDTIME":           FUNCTION,
	"CONVERT_TZ":        FUNCTION,
	"CURDATE":           FUNCTION,
	"CURRENT_DATE":      FUNCTION,
	"CURRENT_TIME":      FUNCTION,
	"CURRENT_TIMESTAMP": FUNCTION,
	"CURTIME":           FUNCTION,
	"DATE":              FUNCTION,
	"DATE_ADD":          FUNCTION,
	"DATE_FORMAT":       FUNCTION,
	"DATE_SUB":          FUNCTION,
	"DATEDIFF":          FUNCTION,
	"DAY":               FUNCTION,
	"DAYNAME":           FUNCTION,
	"DAYOFMONTH":        FUNCTION,
	"DAYOFWEEK":         FUNCTION,
	"DAYOFYEAR":         FUNCTION,
	"EXTRACT":           FUNCTION,
	"FROM_DAYS":         FUNCTION,
	"FROM_UNIXTIME":     FUNCTION,
	"GET_FORMAT":        FUNCTION,
	"HOUR":              FUNCTION,
	"LAST_DAY":          FUNCTION,
	"LOCALTIME":         FUNCTION,
	"LOCALTIMESTAMP":    FUNCTION,
	"MAKEDATE":          FUNCTION,
	"MAKETIME":          FUNCTION,
	"MICROSECOND":       FUNCTION,
	"MINUTE":            FUNCTION,
	"MONTH":             FUNCTION,
	"MONTHNAME":         FUNCTION,
	"NOW":               FUNCTION,
	"PERIOD_ADD":        FUNCTION,
	"PERIOD_DIFF":       FUNCTION,
	"QUARTER":           FUNCTION,
	"SEC_TO_TIME":       FUNCTION,
	"SECOND":            FUNCTION,
	"STR_TO_DATE":       FUNCTION,
	"SUBDATE":           FUNCTION,
	"SUBTIME":           FUNCTION,
	"SYSDATE":           FUNCTION,
	"TIME":              FUNCTION,
	"TIME_FORMAT":       FUNCTION,
	"TIME_TO_SEC":       FUNCTION,
	"TIMEDIFF":          FUNCTION,
	"TIMESTAMP":         FUNCTION,
	"TIMESTAMPADD":      FUNCTION,
	"TIMESTAMPDIFF":     FUNCTION,
	"TO_DAYS":           FUNCTION,
	"TO_SECONDS":        FUNCTION,
	"UNIX_TIMESTAMP":    FUNCTION,
	"UTC_DATE":          FUNCTION,
	"UTC_TIME":          FUNCTION,
	"UTC_TIMESTAMP":     FUNCTION,
	"WEEK":              FUNCTION,
	"WEEKDAY":           FUNCTION,
	"WEEKOFYEAR":        FUNCTION,
	"YEAR":              FUNCTION,
	"YEARWEEK":          FUNCTION,

	/*
	 * Control flow, cast & comparison functions
	 */
	"CAST":     FUNCTION,
	"COALESCE": FUNCTION,
	"CONVERT":  FUNCTION,
	"IF":       FUNCTION,
	"IFNULL":   FUNCTION,
	"ISNULL":   FUNCTION,
	"NULLIF":   FUNCTION,
	"NVL":      FUNCTION,
	"NVL2":     FUNCTION,

	/*
	 * Aggregate & window functions
	 */
	"AVG":             FUNCTION,
	"BIT_AND":         FUNCTION,
	"BIT_OR":          FUNCTION,
	"BIT_XOR":         FUNCTION,
	"COUNT":           FUNCTION,
	"CUME_DIST":       FUNCTION,
	"DENSE_RANK":      FUNCTION,
	"FIRST_VALUE":     FUNCTION,
	"GROUP_CONCAT":    FUNCTION,
	"LAG":             FUNCTION,
	"LAST_VALUE":      FUNCTION,
	"LEAD":            FUNCTION,
	"MAX":             FUNCTION,
	"MEDIAN":          FUNCTION,
	"MIN":             FUNCTION,
	"NTH_VALUE":       FUNCTION,
	"NTILE":           FUNCTION,
	"PERCENT_RANK":    FUNCTION,
	"PERCENTILE_CONT": FUNCTION,
	"PERCENTILE_DISC": FUNCTION,
	"RANK":            FUNCTION,
	"ROW_NUMBER":      FUNCTION,
	"STD":             FUNCTION,
	"STDDEV":          FUNCTION,
	"STDDEV_POP":      FUNCTION,
	"STDDEV_SAMP":     FUNCTION,
	"SUM":             FUNCTION,
	"VAR_POP":         FUNCTION,
	"VAR_SAMP":        FUNCTION,
	"VARIANCE":        FUNCTION,

	/*
	 * JSON functions
	 */
	"JSON_ARRAY":          FUNCTION,
	"JSON_ARRAY_APPEND":   FUNCTION,
	"JSON_ARRAY_INSERT":   FUNCTION,
	"JSON_ARRAYAGG":       FUNCTION,
	"JSON_COMPACT":        FUNCTION,
	"JSON_CONTAINS":       FUNCTION,
	"JSON_CONTAINS_PATH":  FUNCTION,
	"JSON_DEPTH":          FUNCTION,
	"JSON_DETAILED":       FUNCTION,
	"JSON_EQUALS":         FUNCTION,
	"JSON_EXISTS":         FUNCTION,
	"JSON_EXTRACT":        FUNCTION,
	"JSON_INSERT":         FUNCTION,
	"JSON_KEYS":           FUNCTION,
	"JSON_LENGTH":         FUNCTION,
	"JSON_LOOSE":          FUNCTION,
	"JSON_MERGE":          FUNCTION,
	"JSON_MERGE_PATCH":    FUNCTION,
	"JSON_MERGE_PRESERVE": FUNCTION,
	"JSON_NORMALIZE":      FUNCTION,
	"JSON_OBJECT":         FUNCTION,
	"JSON_OBJECTAGG":      FUNCTION,
	"JSON_OVERLAPS":       FUNCTION,
	"JSON_PRETTY":         FUNCTION,
	"JSON_QUERY":          FUNCTION,
	"JSON_QUOTE":          FUNCTION,
	"JSON_REMOVE":         FUNCTION,
	"JSON_REPLACE":        FUNCTION,
	"JSON_SCHEMA_VALID":   FUNCTION,
	"JSON_SEARCH":         FUNCTION,
	"JSON_SET":            FUNCTION,
	"JSON_TYPE":           FUNCTION,
	"JSON_UNQUOTE":        FUNCTION,
	"JSON_VALID":          FUNCTION,
	"JSON_VALUE":          FUNCTION,

	/*
	 * Encryption, network, system & misc MariaDB functions
	 */
	"AES_DECRYPT":    FUNCTION,
	"AES_ENCRYPT":    FUNCTION,
	"BENCHMARK":      FUNCTION,
	"CHARSET":        FUNCTION,
	"COERCIBILITY":   FUNCTION,
	"COLLATION":      FUNCTION,
	"COMPRESS":       FUNCTION,
	"CONNECTION_ID":  FUNCTION,
	"CURRENT_ROLE":   FUNCTION,
	"CURRENT_USER":   FUNCTION,
	"DATABASE":       FUNCTION,
	"DECODE":         FUNCTION,
	"ENCODE":         FUNCTION,
	"FOUND_ROWS":     FUNCTION,
	"GET_LOCK":       FUNCTION,
	"INET_ATON":      FUNCTION,
	"INET_NTOA":      FUNCTION,
	"INET6_ATON":     FUNCTION,
	"INET6_NTOA":     FUNCTION,
	"IS_FREE_LOCK":   FUNCTION,
	"IS_IPV4":        FUNCTION,
	"IS_IPV4_COMPAT": FUNCTION,
	"IS_IPV4_MAPPED": FUNCTION,
	"IS_IPV6":        FUNCTION,
	"IS_USED_LOCK":   FUNCTION,
	"LAST_INSERT_ID": FUNCTION,
	"MD5":            FUNCTION,
	"PASSWORD":       FUNCTION,
	"RELEASE_LOCK":   FUNCTION,
	"ROW_COUNT":      FUNCTION,
	"SCHEMA":         FUNCTION,
	"SESSION_USER":   FUNCTION,
	"SHA":            FUNCTION,
	"SHA1":           FUNCTION,
	"SHA2":           FUNCTION,
	"SLEEP":          FUNCTION,
	"SYSTEM_USER":    FUNCTION,
	"UNCOMPRESS":     FUNCTION,
	"USER":           FUNCTION,
	"UUID":           FUNCTION,
	"UUID_SHORT":     FUNCTION,
	"VALUES":         FUNCTION,
	"VERSION":        FUNCTION,
}

var comparatorMap = map[string]TokenType{
	"<=>": COMPARATOR, // MariaDB NULL-safe equal
	"=":   COMPARATOR,
	"!=":  COMPARATOR, // NOT EQUAL
	"<>":  COMPARATOR, // NOT EQUAL
	">":   COMPARATOR,
	"<":   COMPARATOR,
	">=":  COMPARATOR,
	"<=":  COMPARATOR,
	"<<":  COMPARATOR, // Bitwise left shift
	">>":  COMPARATOR, // Bitwise right shift
	":=":  COMPARATOR, // MariaDB user variable assignment
}

// peekComparator peeks into the subsequent characters trying to identify valid comparator substrings, but
// tries not to match on broken substrings that are not really valid comparators.
func peekComparator(r *bufio.Reader) (string, error) {

	// Peek step by step into subsequent characters to search for a valid comparator
	steps := 1
	sequence := ""
	for {
		b, errPeek := r.Peek(steps)
		if errPeek != nil {
			break
		}

		// Convert to string and get last character to analyze
		s := string(b)
		ch := s[len(s)-1]

		// Check if character is plausible comparator
		if strings.Contains("!=<>:", string(ch)) {
			sequence += string(ch)
		} else {
			break
		}

		// Increment bytes to read
		steps++
	}

	// Check if read sequence is valid comparator
	if sequence != "" {

		// Return comparator sequence
		if _, ok := comparatorMap[sequence]; ok {
			return sequence, nil
		}

		// Return error if invalid comparator sequence was detected
		return "", fmt.Errorf("invalid comparator sequence: %s", sequence)
	}

	// Return empty string if sequence was not a comparator
	return "", nil
}

var punctuationMap = map[string]TokenType{
	"(": STARTPARENTHESIS,
	")": ENDPARENTHESIS,
	"[": STARTBRACKET,
	"]": ENDBRACKET,
	"{": STARTBRACE,
	"}": ENDBRACE,
	",": COMMA,
	":": COLON,
}
