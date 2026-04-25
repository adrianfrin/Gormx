# GORMx 中文文档

GORMx 是一个基于 GORM 的泛型仓储封装。它把常见的新增、批量新增、删除、更新、查询、分页和事务操作放到一个通用结构里，减少业务代码里的重复数据库操作。

英文文档：[README.md](../README.md)

## 环境要求

- Go 1.26.2 或更高版本
- GORM v1.31.1 或更高版本

## 安装

```bash
go get github.com/flandersRin/gormx
```

## 快速开始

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

## 主要能力

- 为结构体模型提供通用仓储。
- 支持单条新增、批量新增、删除、更新、查询和分页查询。
- 支持事务方法，事务上下文会自动传给同一次调用里的仓储方法。
- 自动识别 GORM 主键标签，没有主键标签时默认使用 `id` 字段。
- 查询默认过滤内置的软删除标记。
- 不引入额外日志库，也不再依赖第三方错误包装库，错误包装使用 Go 标准库。

## 常用方法

### 新增

```go
err := repo.Insert(ctx, &User{Name: "Alice"})
```

### 批量新增

```go
rows, err := repo.BatchInsert(ctx, []*User{
	{Name: "Alice"},
	{Name: "Bob"},
}, 100)
```

### 按主键查询

```go
user, err := repo.SelectOneByPK(ctx, 1)
```

### 按条件查询

```go
users, err := repo.SelectByMap(ctx, map[string]any{
	"Name": "Alice",
})
```

条件里的字段名可以写成驼峰形式，内部会转换成下划线形式。

### 按主键更新

```go
rows, err := repo.UpdateByPKWithMap(ctx, 1, map[string]any{
	"Name": "Alice Lee",
})
```

更新数据里如果包含自动创建时间或自动更新时间字段，会自动移除，避免手动覆盖数据库维护的时间。

### 分页查询

```go
users, total, err := repo.PageSelect(ctx, &gormx.PageParam{
	PageNo:   1,
	PageSize: 20,
	OrderBy:  "id desc",
}, "name like ?", "%Alice%")
```

### 事务

```go
err := repo.InTx(ctx, func(ctx context.Context) error {
	if err := repo.Insert(ctx, &User{Name: "Alice"}); err != nil {
		return err
	}

	_, err := repo.UpdateByPKWithMap(ctx, 1, map[string]any{
		"Name": "Alice Lee",
	})
	return err
})
```

## 代码检查

```bash
go test ./...
```

## 开源协议

MIT
