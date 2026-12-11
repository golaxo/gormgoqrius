package tests

import (
	"slices"
	"testing"

	"github.com/golaxo/goqrius"
	"github.com/golaxo/gormgoqrius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefault(t *testing.T) {
	t.Parallel()

	for engine, openDB := range dbEngines() {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()

			for name, test := range DefaultScenarios() {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					db := openDB(t)
					require.NoError(t, db.AutoMigrate(&User{}))
					require.NoError(t, db.CreateInBatches(&test.ToMigrate, len(test.ToMigrate)).Error)

					e, err := goqrius.Parse(test.Input)
					require.NoError(t, err)

					whereClause := gormgoqrius.WhereClause(e)

					var actual []*User

					tx := db
					if whereClause != nil {
						tx = tx.Where(whereClause)
					}

					require.NoError(t, tx.Debug().Find(&actual).Error)

					expected := make([]*User, 0, len(test.ToMigrate))
					for _, user := range test.ToMigrate {
						if slices.Contains(test.ExpectedIDs, user.ID) {
							expected = append(expected, user)
						}
					}

					assert.ElementsMatch(t, expected, actual)
				})
			}
		})
	}
}
