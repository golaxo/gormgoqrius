package tests

import (
	"testing"

	"github.com/golaxo/goqrius"

	"github.com/golaxo/gormgoqrius"
)

func TestSQLInjection(t *testing.T) {
	t.Parallel()

	for engine, openDB := range dbEngines() {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()

			cases := map[string]struct {
				input     string
				toMigrate []*User
			}{
				"delete inside value filter": {
					input:     "name eq 'DELETE * FROM users;'",
					toMigrate: DefaultUsers(),
				},
				"drop table inside value": {
					input:     "surname eq 'drop table users'",
					toMigrate: DefaultUsers(),
				},
			}
			for name, test := range cases {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					db := openDB(t)
					if err := db.AutoMigrate(&User{}); err != nil {
						t.Fatalf("migrate users: %v", err)
					}

					if err := db.CreateInBatches(&test.toMigrate, len(test.toMigrate)).Error; err != nil {
						t.Fatalf("insert users: %v", err)
					}

					e, err := goqrius.Parse(test.input)
					if err != nil {
						t.Fatalf("parse filter: %v", err)
					}

					whereClause := gormgoqrius.WhereClause(e)
					if whereClause == nil {
						t.Fatal("expected a non-nil where clause")
					}

					var actual []*User
					if queryErr := db.Where(whereClause).Debug().Find(&actual).Error; queryErr != nil {
						t.Fatalf("query users: %v", queryErr)
					}

					if len(actual) != 0 {
						t.Errorf("expected no matching users, got %v", actual)
					}

					var count int64
					if countErr := db.Model(&User{}).Count(&count).Error; countErr != nil {
						t.Fatalf("count users: %v", countErr)
					}

					if want := int64(len(test.toMigrate)); count != want {
						t.Errorf("user count = %d, want %d", count, want)
					}
				})
			}
		})
	}
}
