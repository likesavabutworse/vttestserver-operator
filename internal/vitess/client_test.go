package vitess

import (
	"slices"
	"testing"
)

const shardedVSchema = `{
  "sharded": true,
  "vindexes": {"xxhash": {"type": "xxhash"}},
  "tables": {
    "customer": {
      "column_vindexes": [{"column": "customer_id", "name": "xxhash"}],
      "auto_increment": {"column": "customer_id", "sequence": "customer_seq"}
    }
  }
}`

func TestParseVSchema(t *testing.T) {
	vs, err := ParseVSchema([]byte(shardedVSchema))
	if err != nil {
		t.Fatal(err)
	}
	if !vs.Sharded || vs.Tables["customer"].AutoIncrement.Sequence != "customer_seq" {
		t.Fatalf("unexpected: %v", vs)
	}
	if _, err := ParseVSchema([]byte(`{"sharded": true, "tabels": {}}`)); err == nil {
		t.Fatal("a typo in a field name must be an error")
	}
	if _, err := ParseVSchema([]byte(`nope`)); err == nil {
		t.Fatal("want error for invalid JSON")
	}
	if _, err := ParseVSchema([]byte(`{}`)); err != nil {
		t.Fatalf("an empty VSchema is valid: %v", err)
	}
}

func TestSplitStatements(t *testing.T) {
	cases := map[string]struct {
		sql  string
		want []string
	}{
		"comments and quoted semicolons": {
			sql: `-- sequences
create table if not exists customer_seq(id int, next_id bigint, cache bigint, primary key(id)) comment 'vitess_sequence';
insert into customer_seq(id, next_id, cache) values(0, 1000, 100) on duplicate key update id = id; # keep
create table if not exists t(a varchar(10) default 'x;y', b int) comment "semi;colon";
select 1`,
			// A comment stays with the statement after it: MySQL ignores it.
			want: []string{
				"-- sequences\ncreate table if not exists customer_seq(id int, next_id bigint, cache bigint, primary key(id)) comment 'vitess_sequence'",
				"insert into customer_seq(id, next_id, cache) values(0, 1000, 100) on duplicate key update id = id",
				"# keep\ncreate table if not exists t(a varchar(10) default 'x;y', b int) comment \"semi;colon\"",
				"select 1",
			},
		},
		"semicolon in a block comment": {
			sql:  "/* setup; v2 */ CREATE TABLE a (id INT);",
			want: []string{"/* setup; v2 */ CREATE TABLE a (id INT)"},
		},
		// In MySQL, -- starts a comment only when a space follows.
		"double minus without a space": {
			sql:  "INSERT INTO t VALUES (5--3);",
			want: []string{"INSERT INTO t VALUES (5--3)"},
		},
		"only a comment after the last statement": {
			sql:  "select 1;\n-- end\n",
			want: []string{"select 1"},
		},
		"empty": {sql: "  ;; \n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := SplitStatements(c.sql)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, c.want) {
				t.Fatalf("got %q\nwant %q", got, c.want)
			}
		})
	}
}
