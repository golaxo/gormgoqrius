// Package gormgoqrius provides a GORM dialect for goqrius.
package gormgoqrius

import (
	"strconv"

	"github.com/golaxo/goqrius"
	"gorm.io/gorm/clause"
)

// ColumnResolver optionally maps a filter field to a database column.
// Returning false keeps the original field name.
type ColumnResolver func(name string) (column clause.Column, handled bool)

// WhereClause transforms a goqrius.Expression into a GORM clause.
// The return value can be nil, meaning there was no query.
func WhereClause(e goqrius.Expression) clause.Expression {
	return WhereClauseWithResolver(e, nil)
}

// WhereClauseWithResolver transforms an expression using optional column mappings.
// A nil resolver or an unhandled field keeps the original field name.
// The caller is responsible for any joins needed by resolved columns.
func WhereClauseWithResolver(e goqrius.Expression, resolver ColumnResolver) clause.Expression {
	return toClauseExpression(e, resolver)
}

// toClauseExpression converts a parser.Expression into a GORM clause.Expression
// supported operations: and, or, not, eq, ne, gt, ge, lt, le.
func toClauseExpression(e goqrius.Expression, resolver ColumnResolver) clause.Expression {
	switch v := e.(type) {
	case *goqrius.AndExpr:
		left := toClauseExpression(v.Left, resolver)
		right := toClauseExpression(v.Right, resolver)

		return clause.And(left, right)
	case *goqrius.OrExpr:
		left := toClauseExpression(v.Left, resolver)
		right := toClauseExpression(v.Right, resolver)

		return clause.Or(left, right)
	case *goqrius.FilterExpr:
		col, val, ok := splitComparisonSides(v.Left, v.Right, resolver)
		if !ok {
			return nil
		}

		switch v.Operator {
		case goqrius.Eq:
			return clause.Eq{Column: col, Value: val}
		case goqrius.NotEq:
			return clause.Neq{Column: col, Value: val}
		case goqrius.GreaterThan:
			return clause.Gt{Column: col, Value: val}
		case goqrius.GreaterThanOrEqual:
			return clause.Gte{Column: col, Value: val}
		case goqrius.LessThan:
			return clause.Lt{Column: col, Value: val}
		case goqrius.LessThanOrEqual:
			return clause.Lte{Column: col, Value: val}
		default:
			return nil
		}
	case *goqrius.NotExpr:
		inner := toClauseExpression(v.Right, resolver)
		if inner == nil {
			return nil
		}

		return clause.Not(inner)
	case *goqrius.Identifier:
		return clause.Expr{SQL: "?", Vars: []any{resolveColumn(v.Value, resolver)}}
	case *goqrius.IntegerLiteral:
		return clause.Expr{SQL: "?", Vars: []any{parseInt(v.Value)}}
	case *goqrius.StringLiteral:
		return clause.Expr{SQL: "?", Vars: []any{v.Value}}
	case *goqrius.Null:
		return clause.Expr{SQL: "NULL"}
	default:
		return nil
	}
}

func resolveColumn(name string, resolver ColumnResolver) clause.Column {
	if resolver != nil {
		if column, handled := resolver(name); handled {
			return column
		}
	}

	return clause.Column{Name: name}
}

//nolint:nonamedreturns // named returns make sense here
func splitComparisonSides(
	lid *goqrius.Identifier,
	right goqrius.Value,
	resolver ColumnResolver,
) (column, value any, ok bool) {
	column = resolveColumn(lid.Value, resolver)
	// Right can be int, string or null
	switch rv := right.(type) {
	case *goqrius.IntegerLiteral:
		value = parseInt(rv.Value)

		return column, value, true
	case *goqrius.StringLiteral:
		value = rv.Value

		return column, value, true
	case *goqrius.Null:
		// Let GORM render IS NULL / IS NOT NULL
		value = nil

		return column, value, true
	default:
		return nil, nil, false
	}
}

func parseInt(s string) any {
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}

	if u, err := strconv.ParseUint(s, 10, 64); err == nil {
		return u
	}

	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}

	return s
}
