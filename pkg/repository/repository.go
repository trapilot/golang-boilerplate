package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"go-web-app/pkg/cache"
	"go-web-app/pkg/database"
)

// Repository represents a generic repository interface
type Repository[T any] interface {
	// Basic CRUD operations
	GetByID(ctx context.Context, id interface{}) (*T, error)
	GetByField(ctx context.Context, field string, value interface{}) (*T, error)
	Create(ctx context.Context, entity *T) error
	CreateWithID(ctx context.Context, entity *T) (interface{}, error)
	Update(ctx context.Context, entity *T) error
	UpdateFields(ctx context.Context, id interface{}, fields map[string]interface{}) error
	Delete(ctx context.Context, id interface{}) error

	// Query operations
	FindAll(ctx context.Context, options *QueryOptions) ([]*T, error)
	FindMany(ctx context.Context, options *QueryOptions) ([]*T, error)
	FindOne(ctx context.Context, options *QueryOptions) (*T, error)

	// Basic UTIL operations
	Count(ctx context.Context, filters []Filter) (int64, error)
	Clear(ctx context.Context, filters []Filter) error
	Increment(ctx context.Context, id interface{}, increments map[string]int64) error
	Exists(ctx context.Context, id interface{}) (bool, error)
	ExistsByField(ctx context.Context, field string, value interface{}) (bool, error)

	// Batch operations
	CreateMany(ctx context.Context, entities []*T) error
	UpdateMany(ctx context.Context, updates map[interface{}]*T) error
	DeleteMany(ctx context.Context, ids []interface{}) error

	// Transaction support
	WithTransaction(ctx context.Context, fn func(repo Repository[T]) error) error
	WithCache(cache cache.Cache, ttl time.Duration) Repository[T]
}

// BaseRepository provides a generic repository implementation with optional caching.
type BaseRepository[T any] struct {
	client       database.Client
	queryBuilder QueryBuilder
	tableName    string
	primaryKey   string
	cacheClient  cache.Cache
	cacheTTL     time.Duration
}

// NewBaseRepository creates a new base repository.
func NewBaseRepository[T any](client database.Client, tableName string, primaryKey string) *BaseRepository[T] {
	if primaryKey == "" {
		primaryKey = "id"
	}

	return &BaseRepository[T]{
		client:       client,
		queryBuilder: NewQueryBuilder(),
		tableName:    tableName,
		primaryKey:   primaryKey,
	}
}

// WithCache returns a copy of the repository with a cache client configured.
func (r *BaseRepository[T]) WithCache(cacheClient cache.Cache, ttl time.Duration) *BaseRepository[T] {
	newRepo := *r
	newRepo.cacheClient = cacheClient
	newRepo.cacheTTL = ttl
	return &newRepo
}

// SetPrimaryKey sets the primary key field name.
func (r *BaseRepository[T]) SetPrimaryKey(key string) *BaseRepository[T] {
	r.primaryKey = key
	return r
}

// Create inserts a new entity.
func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
	query, args, err := r.queryBuilder.Insert(r.tableName).AutoMap(*entity).ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return NewRepositoryError("create", err)
	}

	_, err = r.client.Exec(ctx, query, args...)
	if err != nil {
		return NewRepositoryError("create", err)
	}

	// Invalidate list caches after creation
	r.invalidateListCaches(ctx)
	return nil
}

// CreateWithID inserts a new entity and returns the generated ID.
func (r *BaseRepository[T]) CreateWithID(ctx context.Context, entity *T) (interface{}, error) {
	query, args, err := r.queryBuilder.Insert(r.tableName).AutoMap(*entity).ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return nil, NewRepositoryError("create_with_id", err)
	}

	query += " RETURNING " + r.primaryKey

	var id interface{}
	err = r.client.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return nil, NewRepositoryError("create_with_id", err)
	}

	// Invalidate list caches after creation
	r.invalidateListCaches(ctx)
	return id, nil
}

// GetByID retrieves an entity by its ID, with caching.
func (r *BaseRepository[T]) GetByID(ctx context.Context, id interface{}) (*T, error) {
	var entity T

	if r.cacheClient != nil {
		key := fmt.Sprintf("entity:%T:%v", *new(T), id)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if entity, ok := cached.(*T); ok {
				return entity, nil
			}
		}
	}

	query, args, err := r.queryBuilder.Select("*").
		From(r.tableName).
		Where(r.primaryKey, id).
		ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return nil, NewRepositoryError("get_by_id", err)
	}

	err = r.client.Get(ctx, &entity, query, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, NewRepositoryError("get_by_id", ErrNotFound)
		}
		return nil, NewRepositoryError("get_by_id", err)
	}

	if r.cacheClient != nil {
		key := fmt.Sprintf("entity:%T:%v", *new(T), id)
		_ = r.cacheClient.Set(ctx, key, &entity, r.cacheTTL)
	}

	return &entity, nil
}

// GetByField retrieves an entity by a specific field, with caching.
func (r *BaseRepository[T]) GetByField(ctx context.Context, field string, value interface{}) (*T, error) {
	var entity T

	if r.cacheClient != nil {
		key := fmt.Sprintf("entity:%T:%s:%v", *new(T), field, value)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if entity, ok := cached.(*T); ok {
				return entity, nil
			}
		}
	}

	query, args, err := r.queryBuilder.Select("*").
		From(r.tableName).
		Where(field+" = ?", value).
		ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return nil, NewRepositoryError("get_by_field", err)
	}

	err = r.client.Get(ctx, &entity, query, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, NewRepositoryError("get_by_field", ErrNotFound)
		}
		return nil, NewRepositoryError("get_by_field", err)
	}

	if r.cacheClient != nil {
		key := fmt.Sprintf("entity:%T:%s:%v", *new(T), field, value)
		_ = r.cacheClient.Set(ctx, key, &entity, r.cacheTTL)
	}

	return &entity, nil
}

// Update updates an existing entity.
func (r *BaseRepository[T]) Update(ctx context.Context, id interface{}, entity *T) error {
	query, args, err := r.queryBuilder.Update(r.tableName).
		AutoMap(*entity).
		Where(r.primaryKey, id).
		ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return NewRepositoryError("update", err)
	}

	result, err := r.client.Exec(ctx, query, args...)
	if err != nil {
		return NewRepositoryError("update", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return NewRepositoryError("update", err)
	}

	if rowsAffected == 0 {
		return NewRepositoryError("update", ErrNotFound)
	}

	// Invalidate cache after successful update
	r.invalidateEntityCacheByID(ctx, id)
	r.invalidateListCaches(ctx)
	return nil
}

// UpdateFields updates specific fields of an entity.
func (r *BaseRepository[T]) UpdateFields(ctx context.Context, id interface{}, fields map[string]interface{}) error {
	builder := r.queryBuilder.Update(r.tableName).SetMap(fields).Where(r.primaryKey+" = ?", id)

	query, args, err := builder.ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return NewRepositoryError("update_fields", err)
	}

	result, err := r.client.Exec(ctx, query, args...)
	if err != nil {
		return NewRepositoryError("update_fields", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return NewRepositoryError("update_fields", err)
	}

	if rowsAffected == 0 {
		return NewRepositoryError("update_fields", ErrNotFound)
	}

	// Invalidate cache after successful update
	r.invalidateEntityCacheByID(ctx, id)
	r.invalidateListCaches(ctx)
	return nil
}

// Delete removes an entity by ID.
func (r *BaseRepository[T]) Delete(ctx context.Context, id interface{}) error {
	query, args, err := r.queryBuilder.Delete(r.tableName).
		Where(r.primaryKey, id).
		ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return NewRepositoryError("delete", err)
	}

	result, err := r.client.Exec(ctx, query, args...)
	if err != nil {
		return NewRepositoryError("delete", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return NewRepositoryError("delete", err)
	}

	if rowsAffected == 0 {
		return NewRepositoryError("delete", ErrNotFound)
	}

	// Invalidate cache after successful delete
	r.invalidateEntityCacheByID(ctx, id)
	r.invalidateListCaches(ctx)
	return nil
}

// FindAll retrieves entities with optional filtering, sorting, and pagination.
func (r *BaseRepository[T]) FindAll(ctx context.Context, options *QueryOptions) ([]*T, error) {
	var entities []*T

	if r.cacheClient != nil {
		key := fmt.Sprintf("list:%T:%+v", *new(T), options)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if entities, ok := cached.([]*T); ok {
				return entities, nil
			}
		}
	}

	builder := r.queryBuilder.Select("*").From(r.tableName)
	if options != nil {
		if len(options.Filters) > 0 {
			builder = builder.WhereFilter(options.Filters)
		}
		if len(options.Sorts) > 0 {
			builder = builder.OrderBySort(options.Sorts)
		}
		if options.Pagination != nil {
			builder = builder.Paginate(options.Pagination)
		}
	}

	query, args, err := builder.ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return nil, NewRepositoryError("FindAll", err)
	}

	err = r.client.Select(ctx, &entities, query, args...)
	if err != nil {
		return nil, NewRepositoryError("FindAll", err)
	}

	if r.cacheClient != nil {
		key := fmt.Sprintf("list:%T:%+v", *new(T), options)
		_ = r.cacheClient.Set(ctx, key, entities, r.cacheTTL)
	}

	return entities, nil
}

// FindMany is an alias for FindAll.
func (r *BaseRepository[T]) FindMany(ctx context.Context, options *QueryOptions) ([]*T, error) {
	var entities []*T

	if r.cacheClient != nil {
		key := fmt.Sprintf("list:%T:%+v", *new(T), options)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if entities, ok := cached.([]*T); ok {
				return entities, nil
			}
		}
	}

	builder := r.queryBuilder.Select("*").From(r.tableName)
	if options != nil {
		if len(options.Filters) > 0 {
			builder = builder.WhereFilter(options.Filters)
		}
		if len(options.Sorts) > 0 {
			builder = builder.OrderBySort(options.Sorts)
		}
		if options.Pagination != nil {
			builder = builder.Paginate(options.Pagination)
		}
	}

	query, args, err := builder.ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return nil, NewRepositoryError("FindMany", err)
	}

	err = r.client.Select(ctx, &entities, query, args...)
	if err != nil {
		return nil, NewRepositoryError("FindMany", err)
	}

	if r.cacheClient != nil {
		key := fmt.Sprintf("list:%T:%+v", *new(T), options)
		_ = r.cacheClient.Set(ctx, key, entities, r.cacheTTL)
	}

	return entities, nil
}

// FindOne finds a single entity, automatically limiting the result to 1.
func (r *BaseRepository[T]) FindOne(ctx context.Context, options *QueryOptions) (*T, error) {
	if options == nil {
		options = &QueryOptions{}
	}
	options.Pagination = &Pagination{Page: 1, PageSize: 1}

	if r.cacheClient != nil {
		key := fmt.Sprintf("one:%T:%+v", *new(T), options)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if result, ok := cached.(*T); ok {
				return result, nil
			}
		}
	}

	results, err := r.FindAll(ctx, options)
	if err != nil {
		return nil, err
	}
	if len(results) == 0 {
		return nil, NewRepositoryError("FindOne", ErrNotFound)
	}

	if r.cacheClient != nil {
		key := fmt.Sprintf("one:%T:%+v", *new(T), options)
		_ = r.cacheClient.Set(ctx, key, results[0], r.cacheTTL)
	}
	return results[0], nil
}

// Count returns the total number of entities matching the filters, with caching.
func (r *BaseRepository[T]) Count(ctx context.Context, filters []Filter) (int64, error) {
	var count int64

	if r.cacheClient != nil {
		key := fmt.Sprintf("count:%T:%+v", *new(T), filters)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if count, ok := cached.(int64); ok {
				return count, nil
			}
		}
	}

	builder := r.queryBuilder.Count().From(r.tableName)
	if len(filters) > 0 {
		builder = builder.WhereFilter(filters)
	}

	query, args, err := builder.ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return 0, NewRepositoryError("count", err)
	}

	err = r.client.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, NewRepositoryError("count", err)
	}

	if r.cacheClient != nil {
		key := fmt.Sprintf("count:%T:%+v", *new(T), filters)
		_ = r.cacheClient.Set(ctx, key, count, r.cacheTTL)
	}

	return count, nil
}

// Clear data
func (r *BaseRepository[T]) Clear(ctx context.Context, filters []Filter) error {
	builder := r.queryBuilder.Delete(r.tableName)
	if len(filters) > 0 {
		builder = builder.WhereFilter(filters)
	}

	query, args, err := builder.ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return NewRepositoryError("clear", err)
	}

	_, err = r.client.Exec(ctx, query, args...)
	if err != nil {
		return NewRepositoryError("clear", err)
	}

	// Invalidate cache after successful delete
	r.invalidateListCaches(ctx)
	return nil

}

// Increment increments a numeric field by a value.
func (r *BaseRepository[T]) Increment(ctx context.Context, id interface{}, increments map[string]int64) error {
	setClauses := make([]string, 0, len(increments))
	args := make([]interface{}, 0, len(increments)+1)

	for field, inc := range increments {
		setClauses = append(setClauses, fmt.Sprintf("%s = %s + ?", field, field))
		args = append(args, inc)
	}

	sql := fmt.Sprintf("UPDATE %s SET %s WHERE %s = ?", r.tableName, strings.Join(setClauses, ", "), r.primaryKey)
	args = append(args, id)

	result, err := r.client.Exec(ctx, sql, args...)
	if err != nil {
		return NewRepositoryError("increment", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return NewRepositoryError("increment", err)
	}

	if rowsAffected == 0 {
		return NewRepositoryError("increment", ErrNotFound)
	}

	// Invalidate cache after successful increment
	r.invalidateEntityCacheByID(ctx, id)
	r.invalidateListCaches(ctx)
	return nil
}

// Exists checks if an entity exists by ID, with caching.
func (r *BaseRepository[T]) Exists(ctx context.Context, id interface{}) (bool, error) {
	var count int64

	if r.cacheClient != nil {
		key := fmt.Sprintf("exists:%T:%v", *new(T), id)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if exists, ok := cached.(bool); ok {
				return exists, nil
			}
		}
	}

	query, args, err := r.queryBuilder.Count().
		From(r.tableName).
		Where(r.primaryKey, id).
		ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return false, NewRepositoryError("exists", err)
	}

	err = r.client.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return false, NewRepositoryError("exists", err)
	}

	exists := count > 0
	if r.cacheClient != nil {
		key := fmt.Sprintf("exists:%T:%v", *new(T), id)
		_ = r.cacheClient.Set(ctx, key, exists, r.cacheTTL)
	}

	return exists, nil
}

// ExistsByField checks if an entity exists by a specific field, with caching.
func (r *BaseRepository[T]) ExistsByField(ctx context.Context, field string, value interface{}) (bool, error) {
	var count int64

	if r.cacheClient != nil {
		key := fmt.Sprintf("exists:%T:%s:%v", *new(T), field, value)
		if cached, err := r.cacheClient.Get(ctx, key); err == nil {
			if exists, ok := cached.(bool); ok {
				return exists, nil
			}
		}
	}

	query, args, err := r.queryBuilder.Count().
		From(r.tableName).
		Where(field+" = ?", value).
		ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return false, NewRepositoryError("exists_by_field", err)
	}

	err = r.client.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return false, NewRepositoryError("exists_by_field", err)
	}

	exists := count > 0
	if r.cacheClient != nil {
		key := fmt.Sprintf("exists:%T:%s:%v", *new(T), field, value)
		_ = r.cacheClient.Set(ctx, key, exists, r.cacheTTL)
	}

	return exists, nil
}

// BatchCreate inserts multiple entities using a single transaction.
func (r *BaseRepository[T]) BatchCreate(ctx context.Context, entities []*T) error {
	if len(entities) == 0 {
		return nil
	}

	if err := r.WithTransaction(ctx, func(tx database.Transaction) error {
		for _, entity := range entities {
			sql, args, err := r.queryBuilder.Insert(r.tableName).AutoMap(*entity).ToSQL()
			if err != nil {
				return NewRepositoryError("batch_create", err)
			}
			_, err = tx.Exec(ctx, sql, args...)
			if err != nil {
				return NewRepositoryError("batch_create", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	r.invalidateListCaches(ctx)
	return nil
}

// BatchUpdate updates multiple entities using a single transaction.
func (r *BaseRepository[T]) BatchUpdate(ctx context.Context, updates map[interface{}]*T) error {
	if len(updates) == 0 {
		return nil
	}

	if err := r.WithTransaction(ctx, func(tx database.Transaction) error {
		for id, entity := range updates {
			sql, args, err := r.queryBuilder.Update(r.tableName).
				AutoMap(*entity).
				Where(r.primaryKey, id).
				ToSQL()
			if err != nil {
				return NewRepositoryError("batch_update", err)
			}
			_, err = tx.Exec(ctx, sql, args...)
			if err != nil {
				return NewRepositoryError("batch_update", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	for id := range updates {
		r.invalidateEntityCacheByID(ctx, id)
	}
	r.invalidateListCaches(ctx)
	return nil
}

// BatchDelete deletes multiple entities by IDs using a single transaction.
func (r *BaseRepository[T]) BatchDelete(ctx context.Context, ids []interface{}) error {
	if len(ids) == 0 {
		return nil
	}

	query, args, err := r.queryBuilder.Delete(r.tableName).
		WhereIn(r.primaryKey, ids...).
		ToSQL()
	if err != nil {
		fmt.Printf(query, args...)
		return NewRepositoryError("batch_delete", err)
	}

	_, err = r.client.Exec(ctx, query, args...)
	if err != nil {
		return NewRepositoryError("batch_delete", err)
	}

	for _, id := range ids {
		r.invalidateEntityCacheByID(ctx, id)
	}
	r.invalidateListCaches(ctx)
	return nil
}

// Query executes a custom query and returns results.
func (r *BaseRepository[T]) Query(ctx context.Context, query string, args ...interface{}) ([]*T, error) {
	// Custom queries are not cached
	var entities []*T
	err := r.client.Select(ctx, &entities, query, args...)
	if err != nil {
		return nil, NewRepositoryError("query", err)
	}
	return entities, nil
}

// QueryOne executes a custom query and returns a single result.
func (r *BaseRepository[T]) QueryOne(ctx context.Context, query string, args ...interface{}) (*T, error) {
	// Custom queries are not cached
	var entity T
	err := r.client.Get(ctx, &entity, query, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, NewRepositoryError("query_one", ErrNotFound)
		}
		return nil, NewRepositoryError("query_one", err)
	}
	return &entity, nil
}

// WithTransaction executes a function within a transaction.
func (r *BaseRepository[T]) WithTransaction(ctx context.Context, fn func(database.Transaction) error) error {
	tx, err := r.client.BeginTx(ctx, nil)
	if err != nil {
		return NewRepositoryError("with_transaction", err)
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Helper methods for cache invalidation
func (r *BaseRepository[T]) invalidateEntityCacheByID(ctx context.Context, id interface{}) {
	if r.cacheClient != nil {
		key := fmt.Sprintf("entity:%T:%v", *new(T), id)
		_ = r.cacheClient.Delete(ctx, key)
	}
}

func (r *BaseRepository[T]) invalidateListCaches(ctx context.Context) {
	if r.cacheClient != nil {
		_ = r.cacheClient.Delete(ctx, fmt.Sprintf("list:%T:*", *new(T)))
		_ = r.cacheClient.Delete(ctx, fmt.Sprintf("count:%T:*", *new(T)))
		_ = r.cacheClient.Delete(ctx, fmt.Sprintf("exists:%T:*", *new(T)))
	}
}
