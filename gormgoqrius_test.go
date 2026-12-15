package gormgoqrius

import (
	"reflect"
	"testing"

	"github.com/golaxo/goqrius"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestGetClause_SQLLite_String(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		filter   string
		wantSQL  string
		wantVars []any
	}{
		"simple eq": {
			filter:   "name eq 'John'",
			wantSQL:  "WHERE `name` = ?",
			wantVars: []any{"John"},
		},
		"simple not": {
			filter:   "not name eq 'John'",
			wantSQL:  "WHERE `name` <> ?",
			wantVars: []any{"John"},
		},
		"simple and condition": {
			filter:   "age gt 18 and age lt 65",
			wantSQL:  "WHERE `age` > ? AND `age` < ?",
			wantVars: []any{int64(18), int64(65)},
		},
		"simple or condition": {
			filter:   "name eq 'John' or age lt 21",
			wantSQL:  "WHERE (`name` = ? OR `age` < ?)",
			wantVars: []any{"John", int64(21)},
		},
		"eq null": {
			filter:   "name eq null",
			wantSQL:  "WHERE `name` IS NULL",
			wantVars: nil,
		},
		"ne null": {
			filter:   "name ne null",
			wantSQL:  "WHERE `name` IS NOT NULL",
			wantVars: nil,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e, err := goqrius.Parse(tt.filter)
			if err != nil {
				t.Fatalf("error not expected: %s", err)
			}

			expr := WhereClause(e)
			if expr == nil {
				t.Fatalf("expected non-nil clause expression")
			}

			sql, vars := renderWhere(t, expr)
			// sqlite quotes identifiers with backticks
			if sql != tt.wantSQL {
				t.Fatalf("unexpected SQL. got=%q want=%q", sql, tt.wantSQL)
			}

			if !reflect.DeepEqual(vars, tt.wantVars) {
				t.Fatalf("unexpected vars. got=%#v want=%#v", vars, tt.wantVars)
			}
		})
	}
}

func TestGetClause_EmptyString(t *testing.T) {
	t.Parallel()

	e, err := goqrius.Parse("")
	if err != nil {
		t.Fatalf("error not expected: %s", err)
	}

	expr := WhereClause(e)
	if expr != nil {
		t.Fatalf("expected nil clause expression")
	}
}

func TestWhereClauseWithResolver(t *testing.T) {
	t.Parallel()

	resolver := func(name string) (clause.Column, bool) {
		switch name {
		case "userID":
			return clause.Column{Name: "user_id"}, true
		case "organizationName":
			return clause.Column{Table: "org", Name: "name"}, true
		default:
			return clause.Column{}, false
		}
	}

	tests := map[string]struct {
		filter   string
		wantSQL  string
		wantVars []any
	}{
		"eq": {
			filter:   "userID eq 3",
			wantSQL:  "WHERE `user_id` = ?",
			wantVars: []any{int64(3)},
		},
		"ne": {
			filter:   "userID ne 3",
			wantSQL:  "WHERE `user_id` <> ?",
			wantVars: []any{int64(3)},
		},
		"gt": {
			filter:   "userID gt 3",
			wantSQL:  "WHERE `user_id` > ?",
			wantVars: []any{int64(3)},
		},
		"ge": {
			filter:   "userID ge 3",
			wantSQL:  "WHERE `user_id` >= ?",
			wantVars: []any{int64(3)},
		},
		"lt": {
			filter:   "userID lt 3",
			wantSQL:  "WHERE `user_id` < ?",
			wantVars: []any{int64(3)},
		},
		"le": {
			filter:   "userID le 3",
			wantSQL:  "WHERE `user_id` <= ?",
			wantVars: []any{int64(3)},
		},
		"qualified column": {
			filter:   "organizationName eq 'MyOrganization'",
			wantSQL:  "WHERE `org`.`name` = ?",
			wantVars: []any{"MyOrganization"},
		},
		"multiple mappings": {
			filter:   "userID eq 3 and organizationName ne 'MyOrganization'",
			wantSQL:  "WHERE `user_id` = ? AND `org`.`name` <> ?",
			wantVars: []any{int64(3), "MyOrganization"},
		},
		"unmapped fields": {
			filter:   "name eq 'John' and surname eq 'Smith'",
			wantSQL:  "WHERE `name` = ? AND `surname` = ?",
			wantVars: []any{"John", "Smith"},
		},
		"mixed mapped and unmapped fields": {
			filter:   "userID eq 3 and name eq 'John'",
			wantSQL:  "WHERE `user_id` = ? AND `name` = ?",
			wantVars: []any{int64(3), "John"},
		},
		"or": {
			filter:   "userID eq 3 or organizationName eq 'MyOrganization'",
			wantSQL:  "WHERE (`user_id` = ? OR `org`.`name` = ?)",
			wantVars: []any{int64(3), "MyOrganization"},
		},
		"not": {
			filter:   "not organizationName eq 'MyOrganization'",
			wantSQL:  "WHERE `org`.`name` <> ?",
			wantVars: []any{"MyOrganization"},
		},
		"nested expressions": {
			filter:   "userID eq 3 and (organizationName eq 'MyOrganization' or name eq 'John')",
			wantSQL:  "WHERE `user_id` = ? AND (`org`.`name` = ? OR `name` = ?)",
			wantVars: []any{int64(3), "MyOrganization", "John"},
		},
		"eq null": {
			filter:  "organizationName eq null",
			wantSQL: "WHERE `org`.`name` IS NULL",
		},
		"ne null": {
			filter:  "organizationName ne null",
			wantSQL: "WHERE `org`.`name` IS NOT NULL",
		},
		"string values are not resolved": {
			filter:   "name eq 'userID'",
			wantSQL:  "WHERE `name` = ?",
			wantVars: []any{"userID"},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e, err := goqrius.Parse(tt.filter)
			if err != nil {
				t.Fatalf("error not expected: %s", err)
			}

			expr := WhereClauseWithResolver(e, resolver)
			if expr == nil {
				t.Fatal("expected non-nil clause expression")
			}

			sql, vars := renderWhere(t, expr)
			if sql != tt.wantSQL {
				t.Fatalf("unexpected SQL. got=%q want=%q", sql, tt.wantSQL)
			}

			if !reflect.DeepEqual(vars, tt.wantVars) {
				t.Fatalf("unexpected vars. got=%#v want=%#v", vars, tt.wantVars)
			}
		})
	}
}

func TestWhereClauseWithResolver_Fallback(t *testing.T) {
	t.Parallel()

	tests := map[string]ColumnResolver{
		"nil resolver": nil,
		"unhandled column": func(string) (clause.Column, bool) {
			return clause.Column{Table: "ignored", Name: "ignored"}, false
		},
	}

	for name, resolver := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			e := goqrius.MustParse("userID eq 3")
			sql, vars := renderWhere(t, WhereClauseWithResolver(e, resolver))
			wantSQL, wantVars := renderWhere(t, WhereClause(e))

			if sql != wantSQL || !reflect.DeepEqual(vars, wantVars) {
				t.Fatalf("unexpected fallback. got=(%q, %#v) want=(%q, %#v)", sql, vars, wantSQL, wantVars)
			}
		})
	}
}

func TestWhereClauseWithResolver_EmptyExpression(t *testing.T) {
	t.Parallel()

	resolver := func(string) (clause.Column, bool) {
		t.Fatal("resolver must not be called for an empty expression")

		return clause.Column{}, false
	}

	if expr := WhereClauseWithResolver(goqrius.MustParse(""), resolver); expr != nil {
		t.Fatal("expected nil clause expression")
	}
}

func TestWhereClauseWithResolver_Identifier(t *testing.T) {
	t.Parallel()

	resolver := func(name string) (clause.Column, bool) {
		if name != "userID" {
			t.Fatalf("unexpected field name: %q", name)
		}

		return clause.Column{Name: "user_id"}, true
	}

	expr := WhereClauseWithResolver(&goqrius.Identifier{Value: "userID"}, resolver)
	sql, vars := renderWhere(t, expr)

	if sql != "WHERE `user_id`" || len(vars) != 0 {
		t.Fatalf("unexpected identifier expression. got=(%q, %#v)", sql, vars)
	}
}

// renderWhere renders the WHERE clause SQL and Vars for a given clause.Expression.
func renderWhere(t *testing.T, expr clause.Expression) (string, []any) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DryRun: true})
	if err != nil {
		t.Fatalf("failed to open gorm sqlite dryrun: %v", err)
	}

	stmt := &gorm.Statement{DB: db}
	stmt.Clauses = map[string]clause.Clause{}
	stmt.AddClause(clause.Where{Exprs: []clause.Expression{expr}})
	c := stmt.Clauses["WHERE"]
	c.Build(stmt)

	return stmt.SQL.String(), stmt.Vars
}
