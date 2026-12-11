package tests

import (
	"slices"
	"testing"

	"github.com/golaxo/goqrius"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"gorm.io/gorm"

	"github.com/golaxo/gormgoqrius"
)

func TestDefault(t *testing.T) {
	t.Parallel()

	for engine, openDB := range dbEngines() {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()

			for name, test := range DefaultScenarios() {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					testDefaultScenario(t, openDB, test)
				})
			}
		})
	}
}

func testDefaultScenario(t *testing.T, openDB func(*testing.T) *gorm.DB, test DefaultTest) {
	t.Helper()

	db := openDB(t)
	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatalf("migrate users: %v", err)
	}

	if err := db.CreateInBatches(&test.ToMigrate, len(test.ToMigrate)).Error; err != nil {
		t.Fatalf("insert users: %v", err)
	}

	e, err := goqrius.Parse(test.Input)
	if err != nil {
		t.Fatalf("parse filter: %v", err)
	}

	whereClause := gormgoqrius.WhereClause(e)

	var actual []*User

	tx := db
	if whereClause != nil {
		tx = tx.Where(whereClause)
	}

	if queryErr := tx.Debug().Find(&actual).Error; queryErr != nil {
		t.Fatalf("query users: %v", queryErr)
	}

	expected := make([]*User, 0, len(test.ToMigrate))
	for _, user := range test.ToMigrate {
		if slices.Contains(test.ExpectedIDs, user.ID) {
			expected = append(expected, user)
		}
	}

	opts := []cmp.Option{
		cmpopts.EquateEmpty(),
		cmpopts.SortSlices(func(a, b *User) bool { return a.ID < b.ID }),
	}
	if diff := cmp.Diff(expected, actual, opts...); diff != "" {
		t.Errorf("users mismatch (-want +got):\n%s", diff)
	}
}
