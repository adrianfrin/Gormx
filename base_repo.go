// Package gormx 提供基于 GORM 的泛型仓储封装。
package gormx

import (
	"context"
	"fmt"
	"go/ast"
	"reflect"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"gorm.io/gorm/utils"
)

// BaseRepo 是面向单个模型类型的通用仓储。
type BaseRepo[T any] struct {
	GormDB *gorm.DB
	// 泛型参数代表的struct名称，例如：BaseRepo[Pop]
	StructName string
	PrimaryKey string
}

// NewBaseRepo 这个函数的意义在于不暴露db进行初始化，外部只能通过函数DB()获取
func NewBaseRepo[T any](db *gorm.DB) BaseRepo[T] {
	b := BaseRepo[T]{
		GormDB: db,
	}
	if t := modelType[T](); t != nil {
		b.StructName = t.Name()
	}
	b.PrimaryKey = b.parsePrimaryKey()
	return b
}

// WithTransactionCtx 和事务相关的db操作，在取db连接时均采用此方法
func (b *BaseRepo[T]) withTransactionCtx(ctx context.Context) *gorm.DB {
	tx, ok := ctx.Value(contextTxKey{}).(*gorm.DB)
	if ok {
		return tx
	}
	return b.GormDB.WithContext(ctx)
}

// InTx fn是包含了事务操作的方法，只要fn里面有异常，里面的db操作都会回滚
func (b *BaseRepo[T]) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return b.GormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		ctx = context.WithValue(ctx, contextTxKey{}, tx)
		return fn(ctx)
	})
}

func (b *BaseRepo[T]) parsePrimaryKey() string {
	return recursiveParsePrimaryKey(modelType[T]())
}

func recursiveParsePrimaryKey(t reflect.Type) string {
	t = IndirectType(t)
	if t == nil {
		return ""
	}
	if t.Kind() != reflect.Struct {
		return ""
	}

	hasID := false
	for field := range t.Fields() {
		if !ast.IsExported(field.Name) {
			continue
		}

		if field.Anonymous {
			if res := recursiveParsePrimaryKey(field.Type); res != "" {
				return res
			}
			continue
		}

		tagSetting := schema.ParseTagSetting(field.Tag.Get("gorm"), ";")
		columnName := tagSetting["COLUMN"]
		if columnName == "" {
			columnName = schema.NamingStrategy{}.ColumnName("", field.Name)
		}

		if utils.CheckTruth(tagSetting["PRIMARYKEY"], tagSetting["PRIMARY_KEY"]) {
			return columnName
		}

		if columnName == "id" {
			hasID = true
		}
	}
	if hasID {
		return "id"
	}
	return ""
}

// Insert 插入单条记录
func (b *BaseRepo[T]) Insert(ctx context.Context, m *T) (err error) {
	if err = b.withTransactionCtx(ctx).Create(m).Error; err != nil {
		err = fmt.Errorf("db: insert %s error, param: %+v: %w", b.StructName, m, err)
	}
	return
}

// BatchInsert 批量插入
// 注：需要根据插入数据的大小来设置batchSize
func (b *BaseRepo[T]) BatchInsert(ctx context.Context, m []*T, batchSize int) (int64, error) {
	tx := b.withTransactionCtx(ctx).CreateInBatches(m, batchSize)
	if tx.Error != nil {
		return 0, fmt.Errorf("db: batch insert %s error, param: %+v: %w", b.StructName, m, tx.Error)
	}
	return tx.RowsAffected, nil
}

// DeleteByPK 根据主键删除，支持单个主键或者一个主键数组
func (b *BaseRepo[T]) DeleteByPK(ctx context.Context, pks any) (int64, error) {
	var m T
	tx := b.withTransactionCtx(ctx).Where(map[string]any{
		b.PrimaryKey: pks,
	}).Delete(&m)
	if err := tx.Error; err != nil {
		return 0, fmt.Errorf("db: delete %s by pks error, pks: %v: %w", b.StructName, pks, err)
	}
	return tx.RowsAffected, nil
}

// DeleteByMap 根据条件删除，支持零值
// condition示例：{"name","张三"}
// condition里的key兼容驼峰和蛇形
func (b *BaseRepo[T]) DeleteByMap(ctx context.Context, condition map[string]any) (int64, error) {
	c := camel2SnakeForMapKey(condition)
	var m T
	tx := b.withTransactionCtx(ctx).Where(c).Delete(&m)
	if err := tx.Error; err != nil {
		return 0, fmt.Errorf("db: delete %s by map error, condition: %v: %w", b.StructName, condition, err)
	}
	return tx.RowsAffected, nil
}

// UpdateByPK 根据主键更新非空字段
func (b *BaseRepo[T]) UpdateByPK(ctx context.Context, t *T) (int64, error) {
	tx := b.withTransactionCtx(ctx).Model(t).Updates(t)
	if err := tx.Error; err != nil {
		return 0, fmt.Errorf("db: update %s by pk error, param: %+v: %w", b.StructName, t, err)
	}
	return tx.RowsAffected, nil
}

// UpdateByPKWithMap 根据id更新，支持零值
//
// updateData示例：{"age","18"}
//
// 注：这里会删除updateData里的以下字段
// 1、带有gorm标签：autoCreateTime、autoUpdateTime的字段
func (b *BaseRepo[T]) UpdateByPKWithMap(ctx context.Context, pk any, updateData map[string]any) (int64, error) {
	return b.UpdateByMap(ctx, map[string]any{b.PrimaryKey: pk}, updateData)
}

// UpdateByMap 根据条件更新，支持零值
//
// condition示例：{"name","张三"}
// condition里的key兼容驼峰和蛇形
//
// updateData示例：{"age","18"}
//
// 注：这里会删除updateData里的以下字段
// 1、带有gorm标签：autoCreateTime、autoUpdateTime的字段
func (b *BaseRepo[T]) UpdateByMap(ctx context.Context, condition map[string]any, updateData map[string]any) (int64, error) {
	c := camel2SnakeForMapKey(condition)
	b.deleteAutoTime(updateData)

	var m T
	tx := b.withTransactionCtx(ctx).Model(&m).Where(c).Updates(updateData)
	if err := tx.Error; err != nil {
		return 0, fmt.Errorf("db: update %s by map error, condition: %v, updateData: %v: %w", b.StructName, c, updateData, err)
	}
	return tx.RowsAffected, nil
}

func (b *BaseRepo[T]) deleteAutoTime(updateData map[string]any) {
	b.recursiveDeleteAutoTime(modelType[T](), updateData)
}

func (b *BaseRepo[T]) recursiveDeleteAutoTime(t reflect.Type, updateData map[string]any) {
	t = IndirectType(t)
	if t == nil {
		return
	}
	if t.Kind() != reflect.Struct {
		return
	}

	for field := range t.Fields() {
		if field.Anonymous {
			b.recursiveDeleteAutoTime(field.Type, updateData)
		} else {
			tag := field.Tag.Get("gorm")
			autoCreateTime := strings.Contains(tag, "autoCreateTime") &&
				!strings.Contains(tag, "autoCreateTime:false")

			autoUpdateTime := strings.Contains(tag, "autoUpdateTime") &&
				!strings.Contains(tag, "autoUpdateTime:false")
			if autoCreateTime || autoUpdateTime {
				delete(updateData, field.Name)
				delete(updateData, Camel2Snake(field.Name))

				tagSetting := schema.ParseTagSetting(field.Tag.Get("gorm"), ";")
				if columnName := tagSetting["COLUMN"]; columnName != "" {
					delete(updateData, columnName)
				}
			}
		}
	}
}

// SelectOne 条件不能是零值，如果要查零值，请用 SelectOneByMap
func (b *BaseRepo[T]) SelectOne(ctx context.Context, condition *T) (*T, error) {
	return b.selectOne(ctx, condition)
}

// SelectOneByPK 根据主键查找
func (b *BaseRepo[T]) SelectOneByPK(ctx context.Context, pk any) (*T, error) {
	return b.SelectOneByMap(ctx, map[string]any{b.PrimaryKey: pk})
}

// SelectOneByMap 根据条件查找，支持零值
// condition示例：{"name","张三"}
// condition里的key兼容驼峰和蛇形
func (b *BaseRepo[T]) SelectOneByMap(ctx context.Context, condition map[string]any) (*T, error) {
	c := camel2SnakeForMapKey(condition)
	return b.selectOne(ctx, c)
}

func (b *BaseRepo[T]) selectOne(ctx context.Context, condition any) (*T, error) {
	res, err := b._select(ctx, condition)
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, nil
	}
	if len(res) > 1 {
		return nil, fmt.Errorf("db: select one %s error, result must be one, now it is %d, condition %+v", b.StructName, len(res), condition)
	}
	return res[0], err
}

// Select 根据非空字段查询
func (b *BaseRepo[T]) Select(ctx context.Context, condition *T) ([]*T, error) {
	return b._select(ctx, condition)
}

// SelectAll 查询所有
func (b *BaseRepo[T]) SelectAll(ctx context.Context) ([]*T, error) {
	return b.SelectByMap(ctx, map[string]any{})
}

// SelectByPK 根据主键查找，支持单个主键或者一个主键数组
func (b *BaseRepo[T]) SelectByPK(ctx context.Context, pks any) ([]*T, error) {
	return b.SelectByMap(ctx, map[string]any{b.PrimaryKey: pks})
}

// SelectByMap 根据条件查找，支持零值
// condition示例：{"name","张三"}
// condition里的key兼容驼峰和蛇形
func (b *BaseRepo[T]) SelectByMap(ctx context.Context, condition map[string]any) ([]*T, error) {
	c := camel2SnakeForMapKey(condition)
	return b._select(ctx, c)
}

func camel2SnakeForMapKey(condition map[string]any) map[string]any {
	c := make(map[string]any)
	for k, v := range condition {
		c[Camel2Snake(k)] = v
	}
	return c
}

func (b *BaseRepo[T]) _select(ctx context.Context, condition any) ([]*T, error) {
	var (
		m   T
		res []*T
	)
	if err := b.withTransactionCtx(ctx).Model(&m).Where("deleted !=?", Deleted).Where(condition).Find(&res).Error; err != nil {
		return nil, fmt.Errorf("db: select %s error, condition: %+v: %w", b.StructName, condition, err)
	}
	return res, nil
}

// PageParam 是分页查询参数。
type PageParam struct {
	PageNo   int32
	PageSize int32
	OrderBy  string
}

// ListPage 使用调用方传入的 GORM 查询对象执行分页查询。
func (b *BaseRepo[T]) ListPage(_ context.Context, query *gorm.DB, page *PageParam) ([]*T, int32, error) {
	var (
		total int64
		res   []*T
	)
	query = query.Where("deleted !=?", Deleted)
	if page != nil {
		if err := query.Count(&total).Error; err != nil {
			return nil, 0, fmt.Errorf("db: select count %s error: %w", b.StructName, err)
		}
	}
	var orders []string
	if page != nil {
		query = query.Offset(int(page.PageNo-1) * int(page.PageSize)).Limit(int(page.PageSize))
		if page.OrderBy != "" {
			query = query.Order(page.OrderBy)
		}
	}
	if err := query.Find(&res).Error; err != nil {
		return nil, 0, fmt.Errorf("db: select %s error, orders: %s: %w", b.StructName, strings.Join(orders, ","), err)
	}
	if total == 0 {
		total = int64(len(res))
	}
	total32, err := int64ToInt32(total)
	if err != nil {
		return nil, 0, fmt.Errorf("db: select %s total overflow: %w", b.StructName, err)
	}
	return res, total32, nil
}

// PageSelect 使用查询条件和分页参数执行分页查询。
func (b *BaseRepo[T]) PageSelect(ctx context.Context, page *PageParam, query any, args ...any) ([]*T, int32, error) {
	var (
		m     T
		total int64
		res   []*T
	)
	if page != nil {
		if err := b.withTransactionCtx(ctx).Model(&m).Where("deleted !=?", Deleted).Where(query, args...).Count(&total).Error; err != nil {
			return nil, 0, fmt.Errorf("db: select count %s error, query: %+v, args: %+v: %w", b.StructName, query, args, err)
		}
	}
	q := b.withTransactionCtx(ctx).Model(&m).Where("deleted !=?", Deleted).Where(query, args...)
	if page != nil {
		q = q.Offset(int(page.PageNo-1) * int(page.PageSize)).Limit(int(page.PageSize))
		if page.OrderBy != "" {
			q = q.Order(page.OrderBy)
		}
	}
	if err := q.Find(&res).Error; err != nil {
		return nil, 0, fmt.Errorf("db: select %s error, query: %+v, args: %+v: %w", b.StructName, query, args, err)
	}
	if total == 0 {
		total = int64(len(res))
	}
	total32, err := int64ToInt32(total)
	if err != nil {
		return nil, 0, fmt.Errorf("db: select %s total overflow: %w", b.StructName, err)
	}
	return res, total32, nil
}

// Camel2Snake 将驼峰命名转换为下划线命名。
func Camel2Snake(s string) string {
	data := make([]byte, 0, len(s)*2)
	j := false
	num := len(s)
	for i := range num {
		d := s[i]
		// or通过ASCII码进行大小写的转化
		// 65-90（A-Z），97-122（a-z）
		// 判断如果字母为大写的A-Z就在前面拼接一个_
		if i > 0 && d >= 'A' && d <= 'Z' && j {
			data = append(data, '_')
		}
		if d != '_' {
			j = true
		}
		data = append(data, d)
	}
	// ToLower把大写字母统一转小写
	return strings.ToLower(string(data[:]))
}

func int64ToInt32(v int64) (int32, error) {
	const minInt32 = -1 << 31
	const maxInt32 = int64(1<<31 - 1)
	if v < minInt32 {
		return 0, fmt.Errorf("%d is below int32 min %d", v, minInt32)
	}
	if v > maxInt32 {
		return 0, fmt.Errorf("%d exceeds int32 max %d", v, maxInt32)
	}
	//nolint:gosec // 上面已经完整检查 int32 的取值范围。
	return int32(v), nil
}
