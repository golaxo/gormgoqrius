# GormGoQrius

[![version](https://img.shields.io/github/v/release/golaxo/gormgoqrius)](https://img.shields.io/github/v/release/golaxo/gormgoqrius)
[![PR checks](https://github.com/golaxo/gormgoqrius/actions/workflows/pr-checks.yml/badge.svg)](https://github.com/golaxo/gormgoqrius/actions/workflows/pr-checks.yml)
[![CI](https://github.com/golaxo/gormgoqrius/actions/workflows/ci.yml/badge.svg)](https://github.com/golaxo/gormgoqrius/actions/workflows/ci.yml)

> [!WARNING]
> GormGoQrius is under heavy development.

Implementation of [GoQrius][goqrius] for [GORM][gorm].

## ⬇️ Getting Started

To start using it:

```bash
go get github.com/golaxo/gormgoqrius@latest
```

GormGoQrius is using [GORM clauses](https://gorm.io/gen/clause.html) to leverage the SQL `WHERE` clause.
So it can be used as simple as:

```go
filter := "name eq 'John'"
e := goqrius.MustParse(filter)
whereClause := gormgoqrius.WhereClause(e)

var users []*User
db.Clauses(whereClause).Find(&users)
```

## Column mappings

Use `WhereClauseWithResolver` to map selected filter fields to database columns.
Return `false` to keep a field's original name. Passing a nil resolver behaves
like `WhereClause`.

```go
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

filter := "userID eq 3 and organizationName ne 'MyOrganization' and name eq 'John'"
whereClause := gormgoqrius.WhereClauseWithResolver(goqrius.MustParse(filter), resolver)

var users []*User
db.Table("users").
    Joins("JOIN organizations AS org ON org.id = users.organization_id").
    Clauses(whereClause).
    Find(&users)
```

Import `gorm.io/gorm/clause` for `clause.Column`. GORM quotes the resolved table
and column names; comparison values remain parameterized. The library only builds
the filter expression, so the caller must configure any required joins and aliases.

Unmapped fields are still accepted. A resolver is not a field allowlist;
applications that restrict filterable fields should validate the AST separately.

[goqrius]: https://github.com/golaxo/goqrius
[gorm]: https://gorm.io/
