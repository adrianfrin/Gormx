# GORMx

[![Go Reference](https://pkg.go.dev/badge/github.com/flandersRin/gormx.svg)](https://pkg.go.dev/github.com/flandersRin/gormx)

GORMx is a small generic repository layer for [GORM](https://gorm.io/). It keeps common CRUD, batch insert, pagination, transaction, and soft-delete queries in one reusable place while still letting callers use GORM directly for custom queries.

中文文档：[doc/README.md](doc/README.md)

## Requirements

- Go 1.26.2 or later
- GORM v1.31.1 or later

## Installation

```bash
go get github.com/flandersRin/gormx
```

## Quick Start

```go
type User struct {
	ID      uint64 `gorm:"column:id;primaryKey"`
	Name    string `gorm:"column:name"`
	Deleted int8   `gorm:"column:deleted"`
}

repo := gormx.NewBaseRepo[User](db)

if err := repo.Insert(ctx, &User{Name: "Alice"}); err != nil {
	return err
}

user, err := repo.SelectOneByPK(ctx, 1)
if err != nil {
	return err
}
```

## Features

- Generic repository for model structs.
- Insert, batch insert, delete, update, select, and paginated select helpers.
- Transaction helper that passes one transaction through `context.Context`.
- Primary-key detection from GORM tags, with `id` as the default fallback.
- Soft-delete filtering for models using the built-in `Deleted` marker.
- No external logging or error-wrapping libraries. Error wrapping uses the Go standard library.

## Transactions

```go
err := repo.InTx(ctx, func(ctx context.Context) error {
	if err := repo.Insert(ctx, &User{Name: "Alice"}); err != nil {
		return err
	}
	_, err := repo.UpdateByPKWithMap(ctx, 1, map[string]any{"Name": "Alice Lee"})
	return err
})
```

## Validation

```bash
go test ./...
```

## License

MIT
