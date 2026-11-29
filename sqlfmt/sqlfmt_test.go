package sqlfmt

import (
	"fmt"
	"testing"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/formatters"
)

func TestFormat(t *testing.T) {
	var formatTestingData = []struct {
		name string
		sql  string
		want string
	}{
		/*
		 * Simple query with a wide variety of cases
		 */
		{
			name: "Simple query with high variety",
			sql:  `select tble1.col1 as a, ( select unit from tble2 where col4 > 14 and col5 = 'test' ) as b, tble1.col3 as c from ( select col1, col2, col3, col4 from contents where active = true and attr2 = true and attr3 = true and attr4 = true and attr5 = true and attr6 in ( select * from attributes ) and attr6 = true and attr7 = true ) as tble1 where col3 like '%substr%' and col4 > ( select max(salary) from employees ) limit 1`,
			want: `SELECT
  tble1.col1 AS a,
  (
    SELECT
      unit
    FROM tble2
    WHERE col4 > 14 AND col5 = 'test'
  ) AS b,
  tble1.col3 AS c
FROM (
  SELECT
    col1,
    col2,
    col3,
    col4
  FROM contents
  WHERE
    active = true
    AND attr2 = true
    AND attr3 = true
    AND attr4 = true
    AND attr5 = true
    AND attr6 IN (
      SELECT
        *
      FROM attributes
    )
    AND attr6 = true
    AND attr7 = true
) AS tble1
WHERE col3 LIKE '%substr%' AND col4 > (
  SELECT
    MAX(salary)
  FROM employees
)
LIMIT 1`,
		},

		/*
		 * Some simple query samples
		 */
		{
			name: "Fixed values",
			sql:  `select '1', '2'`,
			want: `SELECT
  '1',
  '2'`,
		},
		{
			name: "Select function",
			sql:  `select version()`,
			want: `SELECT
  VERSION()`,
		},
		{
			name: "Nested functions",
			sql:  `select true from m where t < date_format(str_to_date('2022-01-01', '%Y-%m-%d'), '%Y-%m-%d')`,
			want: `SELECT
  true
FROM m
WHERE t < DATE_FORMAT(STR_TO_DATE('2022-01-01', '%Y-%m-%d'), '%Y-%m-%d')`,
		},
		{
			name: "Union select",
			sql:  `select * from xxx union`,
			want: `SELECT
  *
FROM xxx
UNION`,
		},
		{
			name: "Union select with parenthesis",
			sql:  `select * from ((select * from information_schema.tables) union (select * from information_schema.tables))`,
			want: `SELECT
  *
FROM (
  (
    SELECT
      *
    FROM information_schema.tables
  )
  UNION (
    SELECT
      *
    FROM information_schema.tables
  )
)`,
		},
		{
			name: "Join select",
			sql:  `select a.xxx, a.yyy, b.zzz from a left join b on a.id = b.id where b.column > 2`,
			want: `SELECT
  a.xxx,
  a.yyy,
  b.zzz
FROM a
LEFT JOIN b ON a.id = b.id
WHERE b.column > 2`,
		},
		{
			name: "Sub query in first column",
			sql:  `select (select col1 from tble2 where tble2.col3 = tble1.col3 limit 1), col2 from tble1 limit 1`,
			want: `SELECT
  (
    SELECT
      col1
    FROM tble2
    WHERE tble2.col3 = tble1.col3
    LIMIT 1
  ),
  col2
FROM tble1
LIMIT 1`,
		},
		{
			name: "Sub query in last column",
			sql:  `select col0, (select col1 from tble2 where tble2.col3 = tble1.col3 limit 1) from tble1 limit 1`,
			want: `SELECT
  col0,
  (
    SELECT
      col1
    FROM tble2
    WHERE tble2.col3 = tble1.col3
    LIMIT 1
  )
FROM tble1
LIMIT 1`,
		},
		{
			name: "Select ANY",
			sql:  `select any ( select xxx from xxx ) from xxx where xxx limit xxx`,
			want: `SELECT
  ANY (
    SELECT
      xxx
    FROM xxx
  )
FROM xxx
WHERE xxx
LIMIT xxx`,
		},
		{
			name: "With ... as",
			sql:  `with cte_quantity as (select sum(quantity) as total from details group by product_id) select avg(total) average_product_quantity from cte_quantity;`,
			want: `WITH cte_quantity AS (
  SELECT
    SUM(quantity) AS total
  FROM details
  GROUP BY product_id
)
SELECT
  AVG(total) average_product_quantity
FROM cte_quantity;`,
		},

		/*
		 * Query fragments
		 */
		{
			name: "Fragment UNION",
			sql:  `union (select * from information_schema.tables)`,
			want: `UNION (
  SELECT
    *
  FROM information_schema.tables
)`,
		},
		{
			name: "Fragment FROM",
			sql:  `from ` + "`table`" + ` where a=1`,
			want: "FROM `table`\nWHERE a = 1",
		},
		{
			name: "Fragment WHERE",
			sql:  `where a=1 and b=2 order by a`,
			want: `WHERE a = 1 AND b = 2
ORDER BY a`,
		},
		{
			name: "Fragment ORDER",
			sql:  `order by a, b desc limit 10`,
			want: `ORDER BY a, b DESC
LIMIT 10`,
		},
		{
			name: "Fragment LIMIT",
			sql:  `limit 1`,
			want: `LIMIT 1`,
		},
		{
			name: "Fragment JOIN",
			sql:  `left join tble2 on tble1.id = tble2.id where a=1`,
			want: `LEFT JOIN tble2 ON tble1.id = tble2.id
WHERE a = 1`,
		},

		/*
		 * AND / OR clauses
		 */
		{
			name: "AND / OR clauses",
			sql:  `select * from all_hosts where ip = '127.0.0.1' or dns_name = 'localhost'`,
			want: `SELECT
  *
FROM all_hosts
WHERE ip = '127.0.0.1' OR dns_name = 'localhost'`,
		},
		{
			name: "AND / OR clauses long",
			sql:  `select * from all_hosts where ip = '127.0.0.1' or ip = '127.0.0.2' or ip = '127.0.0.3' or dns_name = 'localhost' and protocol = 'tcp'`,
			want: `SELECT
  *
FROM all_hosts
WHERE
  ip = '127.0.0.1'
  OR ip = '127.0.0.2'
  OR ip = '127.0.0.3'
  OR dns_name = 'localhost'
  AND protocol = 'tcp'`,
		},
		{
			name: "AND / OR clauses grouped",
			sql:  `select *  from all_hosts where ip = '127.0.0.1' and ( port = 80 or port = 443) and protocol = 'tcp' limit 1`,
			want: `SELECT
  *
FROM all_hosts
WHERE
  ip = '127.0.0.1'
  AND (
    port = 80
    OR port = 443
  )
  AND protocol = 'tcp'
LIMIT 1`,
		},
		{
			name: "AND / OR clauses grouped nested",
			sql:  `select * from all_hosts where ip = '127.0.0.1' and ((port = 80 and port = 443) or (port = 80 and port = 443)) and protocol = 'tcp' limit 1`,
			want: `SELECT
  *
FROM all_hosts
WHERE
  ip = '127.0.0.1'
  AND (
    (
      port = 80
      AND port = 443
    )
    OR (
      port = 80
      AND port = 443
    )
  )
  AND protocol = 'tcp'
LIMIT 1`,
		},

		/*
		 * Comparators
		 */
		{
			name: "Basic comparators",
			sql:  `select * from tble where a=1 and b!=2 and c<>3 and d>4 and e<5 and f>=6 and g<=7`,
			want: `SELECT
  *
FROM tble
WHERE
  a = 1
  AND b != 2
  AND c <> 3
  AND d > 4
  AND e < 5
  AND f >= 6
  AND g <= 7`,
		},
		{
			name: "Basic comparators formatted into one line",
			sql:  `select * from tble where a=1 and b> 2 and c   <   3`,
			want: `SELECT
  *
FROM tble
WHERE
  a = 1
  AND b > 2
  AND c < 3`,
		},
		{
			name: "MariaDB comparators",
			sql:  `select * from tble where a <=> null and (b << 2) > 8 and (c >> 1) = 4`,
			want: `SELECT
  *
FROM tble
WHERE
  a <=> NULL
  AND (b << 2) > 8
  AND (c >> 1) = 4`,
		},

		/*
		 * CASE WHEN ELSE samples
		 */
		{
			name: "CASE WHEN ELSE with CTE",
			sql:  `select roles.is_super, case when roles.is_super then true when roles.is_admin then true else roles.can_create end as can_create_role from roles where rolname = current_user`,
			want: `SELECT
  roles.is_super,
  CASE
    WHEN roles.is_super THEN true
    WHEN roles.is_admin THEN true
    ELSE roles.can_create
  END AS can_create_role
FROM roles
WHERE rolname = CURRENT_USER`,
		},

		/*
		 * Niladic functions
		 */
		{
			name: "Niladic SQL functions",
			sql:  `select current_user, session_user, system_user, user, current_date, current_time, current_timestamp, localtime, localtimestamp`,
			want: `SELECT
  CURRENT_USER,
  SESSION_USER,
  SYSTEM_USER,
  USER,
  CURRENT_DATE,
  CURRENT_TIME,
  CURRENT_TIMESTAMP,
  LOCALTIME,
  LOCALTIMESTAMP`,
		},
		{
			name: "Niladic function colliding with backtick column",
			sql:  "select localtime, `localtime` from test",
			want: "SELECT\n  LOCALTIME,\n  `localtime`\nFROM test",
		},
		{
			name: "Niladic function vs parenthesized function vs backtick column",
			sql:  "select current_timestamp, current_timestamp(), `current_timestamp` from test",
			want: "SELECT\n  CURRENT_TIMESTAMP,\n  CURRENT_TIMESTAMP(),\n  `current_timestamp`\nFROM test",
		},

		/*
		 * Window & nested functions
		 */
		{
			name: "within group",
			sql:  `select percentile_disc(0.5) within group (order by temperature) from city_data;`,
			want: `SELECT
  PERCENTILE_DISC(0.5) WITHIN GROUP (
    ORDER BY temperature
  )
FROM city_data;`,
		},
		{
			name: "nested no function",
			sql:  `select sum(customfn(xxx)) from tble`,
			want: `SELECT
  SUM(customfn (xxx))
FROM tble`,
		},
		{
			name: "nested functions",
			sql:  `select sum(avg(xxx)) from tble`,
			want: `SELECT
  SUM(AVG(xxx))
FROM tble`,
		},
		{
			name: "nested functions 2",
			sql:  `select test, sum(avg(xxx)) from tble`,
			want: `SELECT
  test,
  SUM(AVG(xxx))
FROM tble`,
		},

		/*
		 * INSERT queries
		 */
		{
			name: "Insert VALUES one",
			sql:  `insert into customers (customer_name, contact_name, address, city, postal_code, country) values ('cardinal', 'tom b. erichsen', 'skagen 21', 'stavanger', '4006', 'norway')`,
			want: `INSERT INTO customers
  (customer_name, contact_name, address, city, postal_code, country)
VALUES
  ('cardinal', 'tom b. erichsen', 'skagen 21', 'stavanger', '4006', 'norway')`,
		},
		{
			name: "Insert VALUES multiple",
			sql:  `insert into customers(first_name, last_name, age, country) values ('harry', 'potter', 31, 'usa'), ('chris', 'hemsworth', 43, 'usa'), ('tom', 'holland', 26, 'uk')`,
			want: `INSERT INTO customers
  (first_name, last_name, age, country)
VALUES
  ('harry', 'potter', 31, 'usa'),
  ('chris', 'hemsworth', 43, 'usa'),
  ('tom', 'holland', 26, 'uk')`,
		},
		{
			name: "Insert SET short",
			sql:  `insert into actor set first_name = 'tom', last_name  = 'hanks'`,
			want: `INSERT INTO actor
SET first_name = 'tom', last_name = 'hanks'`,
		},
		{
			name: "Insert SET long",
			sql:  `insert into actor set first_name = 'tom', last_name  = 'hanks', gender  = 'm', country  = 'us'`,
			want: `INSERT INTO actor
SET
  first_name = 'tom',
  last_name = 'hanks',
  gender = 'm',
  country = 'us'`,
		},
		{
			name: "INSERT RETURNING (MariaDB 10.5+)",
			sql:  `insert into users (firstname, lastname) values ('joe', 'cool') returning id`,
			want: `INSERT INTO users
  (firstname, lastname)
VALUES
  ('joe', 'cool')
RETURNING id`,
		},

		/*
		 * UPDATE queries
		 */
		{
			name: "UPDATE SET short",
			sql:  `update customers set contact_name = 'alfred schmidt', city= 'frankfurt' where customer_id = 1`,
			want: `UPDATE customers
SET contact_name = 'alfred schmidt', city = 'frankfurt'
WHERE customer_id = 1`,
		},
		{
			name: "UPDATE SET long",
			sql:  `update customers set contact_name = 'alfred schmidt', city= 'frankfurt', gender= 'm', country= 'germany' where customer_id = 1 and active = true and display = true and accepted = true`,
			want: `UPDATE customers
SET
  contact_name = 'alfred schmidt',
  city = 'frankfurt',
  gender = 'm',
  country = 'germany'
WHERE
  customer_id = 1
  AND active = true
  AND display = true
  AND accepted = true`,
		},

		/*
		 * CREATE / ALTER / DELETE / DROP
		 */
		{
			name: "CREATE DATABASE",
			sql:  `create database if not exists db_name`,
			want: `CREATE DATABASE IF NOT EXISTS db_name`,
		},
		{
			name: "CREATE TABLE",
			sql:  `create table if not exists table_name`,
			want: `CREATE TABLE IF NOT EXISTS table_name`,
		},
		{
			name: "CREATE TABLE with types",
			sql:  `create table if not exists table_name(column1 text, column2 integer, column3 boolean, column4 boolean, primary key(column1,column2))`,
			want: `CREATE TABLE IF NOT EXISTS table_name (
  column1 TEXT,
  column2 INTEGER,
  column3 BOOLEAN,
  column4 BOOLEAN,
  PRIMARY KEY (column1, column2)
)`,
		},
		{
			name: "CREATE TABLE with types complex",
			sql:  `create table companies (id int, name varchar(50), address text, email varchar(50), phone varchar(10))`,
			want: `CREATE TABLE companies (
  id INT,
  name VARCHAR(50),
  address TEXT,
  email VARCHAR(50),
  phone VARCHAR(10)
)`,
		},
		{
			name: "CREATE TABLE AS",
			sql:  `create table customer_backup as (select * from customers)`,
			want: `CREATE TABLE customer_backup AS (
  SELECT
    *
  FROM customers
)`,
		},
		{
			name: "CREATE TABLE AS without parentheses",
			sql:  `create table test_table as select customer_name, contact_name from customers where active = true`,
			want: `CREATE TABLE test_table AS
SELECT
  customer_name,
  contact_name
FROM customers
WHERE active = true`,
		},
		{
			name: "ALTER TABLE ADD",
			sql:  `alter table table_name add column_name boolean`,
			want: `ALTER TABLE table_name ADD column_name BOOLEAN`,
		},
		{
			name: "ALTER TABLE DROP",
			sql:  `alter table table_name drop column column_name`,
			want: `ALTER TABLE table_name DROP COLUMN column_name`,
		},
		{
			name: "ALTER TABLE RENAME",
			sql:  `alter table table_name rename column column_name to new_name`,
			want: `ALTER TABLE table_name RENAME COLUMN column_name TO new_name`,
		},
		{
			name: "ALTER TABLE MODIFY",
			sql:  `alter table table_name modify column column_name integer`,
			want: `ALTER TABLE table_name MODIFY COLUMN column_name INTEGER`,
		},
		{
			name: "DELETE",
			sql:  `delete from t1 where t1.v1 > t1.v2 and t1.v3 > t1.v4 and exists (select * from t2 where t2.v1 = t1.v2 and t2.v2 = t1.v1 and t2.v3 = t1.v3)`,
			want: `DELETE FROM t1
WHERE
  t1.v1 > t1.v2
  AND t1.v3 > t1.v4
  AND EXISTS (
    SELECT
      *
    FROM t2
    WHERE
      t2.v1 = t1.v2
      AND t2.v2 = t1.v1
      AND t2.v3 = t1.v3
  )`,
		},
		{
			name: "DELETE short",
			sql:  `delete from customers`,
			want: `DELETE FROM customers`,
		},
		{
			name: "DROP TABLE",
			sql:  `drop table customers`,
			want: `DROP TABLE customers`,
		},
		{
			name: "LOCK TABLE",
			sql:  `lock table customers`,
			want: `LOCK TABLE customers`,
		},

		/*
		 * Comment variations
		 */
		{
			name: "Comment in simple select",
			sql:  `select xxxx, /* comment */ xxxx`,
			want: `SELECT
  xxxx, /* comment */
  xxxx`,
		},
		{
			name: "Comment dashed in simple select",
			sql: `select xxxx, --comment
        xxxx -- comment`,
			want: `SELECT
  xxxx, --comment
  xxxx -- comment`,
		},
		{
			name: "Comments within quotes (should be ignored)",
			sql:  `select distinct concat('http://', ip, ':', port, '/--') from hosts where port = 80`,
			want: `SELECT DISTINCT
  CONCAT('http://', ip, ':', port, '/--')
FROM hosts
WHERE port = 80`,
		},
		{
			name: "Line comment before comma in SELECT columns",
			sql: `select col1 -- first column
, col2 from tble`,
			want: `SELECT
  col1 -- first column
  ,
  col2
FROM tble`,
		},
		{
			name: "Line comment between SELECT columns with trailing comma",
			sql: `select col1, -- first column
col2, -- second column
col3
from tble`,
			want: `SELECT
  col1, -- first column
  col2, -- second column
  col3
FROM tble`,
		},
		{
			name: "Line comment in WHERE clause",
			sql: `select col1 from tble where col1 = 1 -- check first condition
and col2 = 2`,
			want: `SELECT
  col1
FROM tble
WHERE
  col1 = 1 -- check first condition
  AND col2 = 2`,
		},
		{
			name: "Line comment in JOIN clause",
			sql: `select a.col1 from tble1 a join tble2 b -- joining lookup table
on a.id = b.id where a.col1 = 1`,
			want: `SELECT
  a.col1
FROM tble1 a
JOIN tble2 b -- joining lookup table
  ON a.id = b.id
WHERE a.col1 = 1`,
		},

		/*
		 * Control, transaction & administrative queries
		 */
		{
			name: "Show variables",
			sql:  `show variables like 'version%'`,
			want: `SHOW variables LIKE 'version%'`,
		},
		{
			name: "Begin",
			sql:  `begin`,
			want: `BEGIN`,
		},
		{
			name: "Savepoint",
			sql:  `savepoint savename`,
			want: `SAVEPOINT savename`,
		},
		{
			name: "Rollback",
			sql:  `rollback`,
			want: `ROLLBACK`,
		},
		{
			name: "Rollback to savepoint",
			sql:  `rollback to savepoint savename`,
			want: `ROLLBACK TO SAVEPOINT savename`,
		},
		{
			name: "Release savepoint",
			sql:  `release savepoint savename`,
			want: `RELEASE SAVEPOINT savename`,
		},
		{
			name: "Commit",
			sql:  `commit`,
			want: `COMMIT`,
		},
		{
			name: "Analyze table",
			sql:  `analyze table all_hosts`,
			want: `ANALYZE TABLE all_hosts`,
		},
		{
			name: "Explain select",
			sql:  `explain select * from all_hosts`,
			want: `EXPLAIN
SELECT
  *
FROM all_hosts`,
		},
		{
			name: "Explain analyze select",
			sql:  `explain analyze select id from all_hosts where id > 5`,
			want: `EXPLAIN ANALYZE
SELECT
  id
FROM all_hosts
WHERE id > 5`,
		},
		{
			name: "Deallocate prepare",
			sql:  `deallocate prepare stmt_name`,
			want: `DEALLOCATE prepare stmt_name`,
		},
		{
			name: "Grant select",
			sql:  `GRANT SELECT ON db.t_sql_logs TO 'app_user'@'localhost'`,
			want: `GRANT SELECT ON db.t_sql_logs TO 'app_user'@'localhost'`,
		},
		{
			name: "Revoke select",
			sql:  `REVOKE SELECT ON db.t_sql_logs FROM 'app_user'@'localhost'`,
			want: `REVOKE SELECT ON db.t_sql_logs FROM 'app_user'@'localhost'`,
		},
	}

	for _, tt := range formatTestingData {
		options := formatters.DefaultOptions()
		t.Run(tt.name, func(t *testing.T) {
			got, err := Format(tt.sql, options)
			if err != nil {
				t.Errorf("%v", err)
			} else {
				if tt.want != got {
					t.Errorf("\n=======================\n=== GOT ==============>\n%s\n=======================\n=== WANT =============>\n%s\n=======================", got, tt.want)
				} else {
					fmt.Printf("%s\n%s\n", got, "========================================================================")
				}
			}
		})
	}
}

func TestFormat_SelectModifiers_StartsColumnsOnNewLine(t *testing.T) {
	testCases := []struct {
		name string
		sql  string
		want string
	}{
		{
			name: "distinct-columns",
			sql:  `select distinct address, port from services`,
			want: `SELECT DISTINCT
  address,
  port
FROM services`,
		},
		{
			name: "distinct-single-column",
			sql:  `select distinct address from services`,
			want: `SELECT DISTINCT
  address
FROM services`,
		},
		{
			name: "distinct-wildcard",
			sql:  `select distinct * from services`,
			want: `SELECT DISTINCT
  *
FROM services`,
		},
		{
			name: "distinct-function",
			sql:  `select distinct concat(address, ':', port), ip from services`,
			want: `SELECT DISTINCT
  CONCAT(address, ':', port),
  ip
FROM services`,
		},
		{
			name: "distinct-parenthesized-expression",
			sql:  `select distinct (port + 1), address from services`,
			want: `SELECT DISTINCT
  (port + 1),
  address
FROM services`,
		},
		{
			name: "distinct-row-modifier",
			sql:  `select distinctrow address, port from services`,
			want: `SELECT DISTINCTROW
  address,
  port
FROM services`,
		},
		{
			name: "distinct-comment",
			sql: `select distinct -- unique hosts
 address, port from services`,
			want: `SELECT DISTINCT -- unique hosts
  address,
  port
FROM services`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			formattedSql, errFormattedSql := Format(testCase.sql, formatters.DefaultOptions())
			if errFormattedSql != nil {
				t.Fatalf("Format() error = '%v', want = '<nil>'", errFormattedSql)
			}
			if formattedSql != testCase.want {
				t.Errorf("Format() result = '%v', want = '%v'", formattedSql, testCase.want)
			}

			formattedSqlAgain, errFormattedSqlAgain := Format(formattedSql, formatters.DefaultOptions())
			if errFormattedSqlAgain != nil {
				t.Errorf("Format() repeated error = '%v', want = '<nil>'", errFormattedSqlAgain)
			} else if formattedSqlAgain != formattedSql {
				t.Errorf("Format() repeated result = '%v', want = '%v'", formattedSqlAgain, formattedSql)
			}
		})
	}
}

func TestFormat_CursorStatements_PreservesQuery(t *testing.T) {
	testCases := []struct {
		name string
		sql  string
		want string
	}{
		{
			name: "declare-select",
			sql:  `DECLARE example_hosts CURSOR FOR SELECT * FROM all_hosts WHERE scan_cycle = ?`,
			want: "DECLARE example_hosts CURSOR FOR\nSELECT\n  *\nFROM all_hosts\nWHERE scan_cycle = ?",
		},
		{
			name: "close-cursor",
			sql:  `CLOSE example_hosts`,
			want: `CLOSE example_hosts`,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			formattedSql, errFormattedSql := Format(testCase.sql, formatters.DefaultOptions())
			if errFormattedSql != nil {
				t.Fatalf("Format() error = '%v', want = '<nil>'", errFormattedSql)
			}
			if formattedSql != testCase.want {
				t.Errorf("Format() result = '%v', want = '%v'", formattedSql, testCase.want)
			}
			if err := CompareSemantic(testCase.sql, formattedSql); err != nil {
				t.Errorf("Format() changed query semantics: %v ('%v')", err, formattedSql)
			}
		})
	}
}

func TestCompareSemantic(t *testing.T) {
	tests := []struct {
		name    string
		before  string
		after   string
		wantErr bool
	}{
		{
			name:    "simple",
			before:  "select * from xxx",
			after:   "select\n  *\nFROM xxx",
			wantErr: false,
		},
		{
			name:    "diverged",
			before:  "select a from xxx",
			after:   "SELECT\n  b\nFROM xxx",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CompareSemantic(tt.before, tt.after)
			if (err != nil) != tt.wantErr {
				t.Errorf("CompareSemantic() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRemoveAllWhitespace(t *testing.T) {
	got := removeAllWhitespace("select xxx from xxx")
	want := "selectxxxfromxxx"
	if got != want {
		t.Errorf("want %#v, got %#v", want, got)
	}
}

func Test_removeComments(t *testing.T) {
	tests := []struct {
		name string
		str  string
		want string
	}{
		{
			name: "Dash comment",
			str: `SELECT DISTINCT concat('http://',ip,':',port,'/') -- create string
FROM all_services`,
			want: `SELECT DISTINCT concat('http://',ip,':',port,'/') 
FROM all_services`,
		},
		{
			name: "Hash comment",
			str: `SELECT DISTINCT concat('http://',ip,':',port,'/') # create string
FROM all_services`,
			want: `SELECT DISTINCT concat('http://',ip,':',port,'/') 
FROM all_services`,
		},
		{
			name: "Slash comment",
			str: `SELECT DISTINCT concat('http://',ip,':',port,'/') // create string
FROM all_services`,
			want: `SELECT DISTINCT concat('http://',ip,':',port,'/') 
FROM all_services`,
		},
		{
			name: "Slash multiline comment (stripped)",
			str: `SELECT DISTINCT concat('http://',ip,':',port,'/') /*
 create string # with hash
*/
FROM all_services`,
			want: `SELECT DISTINCT concat('http://',ip,':',port,'/') 
FROM all_services`,
		},
		{
			name: "Dash comment in quotes",
			str:  `SELECT DISTINCT concat(ip,'--',port) FROM all_services`,
			want: `SELECT DISTINCT concat(ip,'--',port) FROM all_services`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeComments(tt.str); got != tt.want {
				t.Errorf("\n=======================\n=== GOT ==============>\n%s\n=======================\n=== WANT =============>\n%s\n=======================", got, tt.want)
			}
		})
	}
}

func TestFormat_MariaDB(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want string
	}{
		{
			name: "Backtick identifiers and reserved words",
			sql:  "select `order`.`group`, `user`.`select` from `order` inner join `user` on `order`.`user_id` = `user`.`id`",
			want: "SELECT\n  `order`.`group`,\n  `user`.`select`\nFROM `order`\nINNER JOIN `user` ON `order`.`user_id` = `user`.`id`",
		},
		{
			name: "INSERT ON DUPLICATE KEY UPDATE short",
			sql:  "insert into users (id, name, email) values (1, 'Fernando', 'f@maia.one') on duplicate key update name = values(name), email = values(email)",
			want: "INSERT INTO users\n  (id, name, email)\nVALUES\n  (1, 'Fernando', 'f@maia.one')\nON DUPLICATE KEY UPDATE name = VALUES(name), email = VALUES(email)",
		},
		{
			name: "INSERT ON DUPLICATE KEY UPDATE long",
			sql:  "insert into users (id, name, email, updated_at) values (1, 'Fernando', 'f@maia.one', now()) on duplicate key update name = values(name), email = values(email), updated_at = now()",
			want: "INSERT INTO users\n  (id, name, email, updated_at)\nVALUES\n  (1, 'Fernando', 'f@maia.one', NOW())\nON DUPLICATE KEY UPDATE\n  name = VALUES(name),\n  email = VALUES(email),\n  updated_at = NOW()",
		},
		{
			name: "REPLACE INTO",
			sql:  "replace into settings (k, v) values ('theme', 'dark')",
			want: "REPLACE INTO settings\n  (k, v)\nVALUES\n  ('theme', 'dark')",
		},
		{
			name: "STRAIGHT_JOIN and SQL_CALC_FOUND_ROWS",
			sql:  "select sql_calc_found_rows u.id, date_format(u.created_at, '%Y-%m-%d') as dt from users u straight_join orders o on o.user_id = u.id where u.deleted_at <=> null limit 10",
			want: "SELECT SQL_CALC_FOUND_ROWS\n  u.id,\n  DATE_FORMAT(u.created_at, '%Y-%m-%d') AS dt\nFROM users u\nSTRAIGHT_JOIN orders o ON o.user_id = u.id\nWHERE u.deleted_at <=> NULL\nLIMIT 10",
		},
		{
			name: "MariaDB hash comments and JSON functions",
			sql:  "select json_unquote(json_extract(meta, '$.role')) as role # extract role\nfrom accounts where id = ?",
			want: "SELECT\n  JSON_UNQUOTE(JSON_EXTRACT(meta, '$.role')) AS role # extract role\nFROM accounts\nWHERE id = ?",
		},
		{
			name: "MariaDB CREATE TABLE types",
			sql:  "create table events (id bigint unsigned auto_increment, payload json, created_at datetime, primary key (id))",
			want: "CREATE TABLE events (\n  id BIGINT UNSIGNED AUTO_INCREMENT,\n  payload JSON,\n  created_at DATETIME,\n  PRIMARY KEY (id)\n)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := formatters.DefaultOptions()
			got, err := Format(tt.sql, opts)
			if err != nil {
				t.Fatalf("Format() unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("\n=== GOT ===\n%s\n=== WANT ===\n%s", got, tt.want)
			}

			// Verify idempotency
			gotAgain, err := Format(got, opts)
			if err != nil {
				t.Fatalf("Format() second pass error: %v", err)
			}
			if gotAgain != tt.want {
				t.Errorf("Not idempotent:\n=== GOT ===\n%s\n=== WANT ===\n%s", gotAgain, tt.want)
			}
		})
	}
}
