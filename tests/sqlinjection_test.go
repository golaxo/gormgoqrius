package tests

import (
	"testing"

	"github.com/golaxo/goqrius"
	"github.com/golaxo/gormgoqrius"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
					require.NoError(t, db.AutoMigrate(&User{}))
					require.NoError(t, db.CreateInBatches(&test.toMigrate, len(test.toMigrate)).Error)

					e, err := goqrius.Parse(test.input)
					require.NoError(t, err)

					whereClause := gormgoqrius.WhereClause(e)
					require.NotNil(t, whereClause)

					var actual []*User
					require.NoError(t, db.Where(whereClause).Debug().Find(&actual).Error)
					assert.Empty(t, actual)

					var count int64
					require.NoError(t, db.Model(&User{}).Count(&count).Error)
					assert.Equal(t, int64(len(test.toMigrate)), count)
				})
			}
		})
	}
}
