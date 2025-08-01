package repository

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// QueryBuilder defines the interface for building SQL queries
type QueryBuilder interface {
	// Select operations
	Select(columns ...string) SelectBuilder
	Count() SelectBuilder

	// Insert operations
	Insert(table string) InsertBuilder

	// Update operations
	Update(table string) UpdateBuilder

	// Delete operations
	Delete(table string) DeleteBuilder
}

// SelectBuilder defines the interface for building SELECT queries
type SelectBuilder interface {
	From(table string) *Builder
	Join(table, on string) *Builder
	LeftJoin(table, on string) *Builder
	RightJoin(table, on string) *Builder
	InnerJoin(table, on string) *Builder
	Where(clause string, args ...interface{}) *Builder
	WhereOr(clause string, args ...interface{}) *Builder
	WhereIn(column string, values ...interface{}) *Builder
	WhereNotIn(column string, values ...interface{}) *Builder
	WhereBetween(column string, start, end interface{}) *Builder
	WhereNull(column string) *Builder
	WhereNotNull(column string) *Builder
	WhereLike(column, pattern string) *Builder
	WhereFilter(filters []Filter) *Builder
	GroupBy(columns ...string) *Builder
	Having(clause string, args ...interface{}) *Builder
	OrderBy(column, order string) *Builder
	OrderBySort(sorts []Sort) *Builder
	Limit(limit int) *Builder
	Offset(offset int) *Builder
	Paginate(pagination *Pagination) *Builder
	ToSQL() (string, []interface{}, error)
}

// InsertBuilder defines the interface for building INSERT queries
type InsertBuilder interface {
	Columns(columns ...string) *Builder
	Values(values ...interface{}) *Builder
	SetMap(data map[string]interface{}) *Builder
	AutoMap(entity interface{}) *Builder
	ToSQL() (string, []interface{}, error)
}

// UpdateBuilder defines the interface for building UPDATE queries
type UpdateBuilder interface {
	Set(column string, value interface{}) *Builder
	SetMap(data map[string]interface{}) *Builder
	AutoMap(entity interface{}) *Builder
	Where(clause string, args ...interface{}) *Builder
	WhereOr(clause string, args ...interface{}) *Builder
	WhereIn(column string, values ...interface{}) *Builder
	WhereNotIn(column string, values ...interface{}) *Builder
	WhereBetween(column string, start, end interface{}) *Builder
	WhereNull(column string) *Builder
	WhereNotNull(column string) *Builder
	WhereLike(column, pattern string) *Builder
	WhereFilter(filters []Filter) *Builder
	ToSQL() (string, []interface{}, error)
}

// DeleteBuilder defines the interface for building DELETE queries
type DeleteBuilder interface {
	Where(clause string, args ...interface{}) *Builder
	WhereOr(clause string, args ...interface{}) *Builder
	WhereIn(column string, values ...interface{}) *Builder
	WhereNotIn(column string, values ...interface{}) *Builder
	WhereBetween(column string, start, end interface{}) *Builder
	WhereNull(column string) *Builder
	WhereNotNull(column string) *Builder
	WhereLike(column, pattern string) *Builder
	WhereFilter(filters []Filter) *Builder
	ToSQL() (string, []interface{}, error)
}

// Builder provides a fluent interface for building SQL queries
type Builder struct {
	queryType   QueryType
	selectCols  []string
	fromTable   string
	joins       []joinClause
	conditions  []condition
	groupBy     []string
	having      []condition
	orderBy     []orderClause
	limitVal    *int
	offsetVal   *int
	insertTable string
	insertCols  []string
	insertVals  [][]interface{}
	updateTable string
	updateSets  []setClause
	deleteTable string
	args        []interface{}
	argIndex    int
}

// QueryType represents the type of SQL query
type QueryType int

const (
	QueryTypeSelect QueryType = iota
	QueryTypeInsert
	QueryTypeUpdate
	QueryTypeDelete
)

type joinClause struct {
	joinType string
	table    string
	on       string
}

type condition struct {
	clause string
	logic  string // AND, OR
}

type orderClause struct {
	column string
	order  string // ASC, DESC
}

type setClause struct {
	column string
	value  interface{}
}

// NewBuilder creates a new query builder
func NewBuilder() *Builder {
	return &Builder{
		args: make([]interface{}, 0),
	}
}

// Select starts a SELECT query
func (b *Builder) Select(columns ...string) *Builder { // Changed return type to *Builder
	b.queryType = QueryTypeSelect
	if len(columns) == 0 {
		b.selectCols = []string{"*"}
	} else {
		b.selectCols = columns
	}
	return b
}

// Count creates a COUNT query
func (b *Builder) Count() *Builder { // Changed return type to *Builder
	b.queryType = QueryTypeSelect
	b.selectCols = []string{"COUNT(*)"}
	return b
}

// From sets the FROM clause
func (b *Builder) From(table string) *Builder { // Changed return type to *Builder
	b.fromTable = table
	return b
}

// Join adds a JOIN clause
func (b *Builder) Join(table, on string) *Builder { // Changed return type to *Builder
	b.joins = append(b.joins, joinClause{
		joinType: "JOIN",
		table:    table,
		on:       on,
	})
	return b
}

// LeftJoin adds a LEFT JOIN clause
func (b *Builder) LeftJoin(table, on string) *Builder { // Changed return type to *Builder
	b.joins = append(b.joins, joinClause{
		joinType: "LEFT JOIN",
		table:    table,
		on:       on,
	})
	return b
}

// RightJoin adds a RIGHT JOIN clause
func (b *Builder) RightJoin(table, on string) *Builder { // Changed return type to *Builder
	b.joins = append(b.joins, joinClause{
		joinType: "RIGHT JOIN",
		table:    table,
		on:       on,
	})
	return b
}

// InnerJoin adds an INNER JOIN clause
func (b *Builder) InnerJoin(table, on string) *Builder { // Changed return type to *Builder
	b.joins = append(b.joins, joinClause{
		joinType: "INNER JOIN",
		table:    table,
		on:       on,
	})
	return b
}

// Where adds a WHERE condition
func (b *Builder) Where(clause string, args ...interface{}) *Builder { // Changed return type to *Builder
	b.conditions = append(b.conditions, condition{
		clause: b.processClause(clause, args...),
		logic:  "AND",
	})
	return b
}

// WhereOr adds a WHERE condition with OR logic
func (b *Builder) WhereOr(clause string, args ...interface{}) *Builder { // Changed return type to *Builder
	b.conditions = append(b.conditions, condition{
		clause: b.processClause(clause, args...),
		logic:  "OR",
	})
	return b
}

// WhereIn adds a WHERE IN condition
func (b *Builder) WhereIn(column string, values ...interface{}) *Builder { // Changed return type to *Builder
	placeholders := make([]string, len(values))
	for i, val := range values {
		placeholders[i] = b.addArg(val)
	}
	clause := fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", "))
	b.conditions = append(b.conditions, condition{
		clause: clause,
		logic:  "AND",
	})
	return b
}

// WhereNotIn adds a WHERE NOT IN condition
func (b *Builder) WhereNotIn(column string, values ...interface{}) *Builder { // Changed return type to *Builder
	placeholders := make([]string, len(values))
	for i, val := range values {
		placeholders[i] = b.addArg(val)
	}
	clause := fmt.Sprintf("%s NOT IN (%s)", column, strings.Join(placeholders, ", "))
	b.conditions = append(b.conditions, condition{
		clause: clause,
		logic:  "AND",
	})
	return b
}

// WhereBetween adds a WHERE BETWEEN condition
func (b *Builder) WhereBetween(column string, start, end interface{}) *Builder { // Changed return type to *Builder
	clause := fmt.Sprintf("%s BETWEEN %s AND %s", column, b.addArg(start), b.addArg(end))
	b.conditions = append(b.conditions, condition{
		clause: clause,
		logic:  "AND",
	})
	return b
}

// WhereNull adds a WHERE IS NULL condition
func (b *Builder) WhereNull(column string) *Builder { // Changed return type to *Builder
	clause := fmt.Sprintf("%s IS NULL", column)
	b.conditions = append(b.conditions, condition{
		clause: clause,
		logic:  "AND",
	})
	return b
}

// WhereNotNull adds a WHERE IS NOT NULL condition
func (b *Builder) WhereNotNull(column string) *Builder { // Changed return type to *Builder
	clause := fmt.Sprintf("%s IS NOT NULL", column)
	b.conditions = append(b.conditions, condition{
		clause: clause,
		logic:  "AND",
	})
	return b
}

// WhereLike adds a WHERE LIKE condition
func (b *Builder) WhereLike(column, pattern string) *Builder { // Changed return type to *Builder
	clause := fmt.Sprintf("%s LIKE %s", column, b.addArg(pattern))
	b.conditions = append(b.conditions, condition{
		clause: clause,
		logic:  "AND",
	})
	return b
}

// WhereFilter adds conditions based on Filter structs
func (b *Builder) WhereFilter(filters []Filter) *Builder { // Changed return type to *Builder
	for _, filter := range filters {
		logic := "AND"
		if filter.Logic == "or" {
			logic = "OR"
		}

		var clause string
		switch strings.ToLower(filter.Operator) {
		case "eq", "=":
			clause = fmt.Sprintf("%s = %s", filter.Field, b.addArg(filter.Value))
		case "ne", "!=", "<>":
			clause = fmt.Sprintf("%s != %s", filter.Field, b.addArg(filter.Value))
		case "gt", ">":
			clause = fmt.Sprintf("%s > %s", filter.Field, b.addArg(filter.Value))
		case "gte", ">=":
			clause = fmt.Sprintf("%s >= %s", filter.Field, b.addArg(filter.Value))
		case "lt", "<":
			clause = fmt.Sprintf("%s < %s", filter.Field, b.addArg(filter.Value))
		case "lte", "<=":
			clause = fmt.Sprintf("%s <= %s", filter.Field, b.addArg(filter.Value))
		case "like":
			clause = fmt.Sprintf("%s LIKE %s", filter.Field, b.addArg(filter.Value))
		case "in":
			if values, ok := filter.Value.([]interface{}); ok {
				placeholders := make([]string, len(values))
				for i, val := range values {
					placeholders[i] = b.addArg(val)
				}
				clause = fmt.Sprintf("%s IN (%s)", filter.Field, strings.Join(placeholders, ", "))
			}
		case "not_in":
			if values, ok := filter.Value.([]interface{}); ok {
				placeholders := make([]string, len(values))
				for i, val := range values {
					placeholders[i] = b.addArg(val)
				}
				clause = fmt.Sprintf("%s NOT IN (%s)", filter.Field, strings.Join(placeholders, ", "))
			}
		case "is_null":
			clause = fmt.Sprintf("%s IS NULL", filter.Field)
		case "is_not_null":
			clause = fmt.Sprintf("%s IS NOT NULL", filter.Field)
		default:
			continue // Skip unknown operators
		}

		if clause != "" {
			b.conditions = append(b.conditions, condition{
				clause: clause,
				logic:  logic,
			})
		}
	}
	return b
}

// GroupBy adds a GROUP BY clause
func (b *Builder) GroupBy(columns ...string) *Builder { // Changed return type to *Builder
	b.groupBy = append(b.groupBy, columns...)
	return b
}

// Having adds a HAVING condition
func (b *Builder) Having(clause string, args ...interface{}) *Builder { // Changed return type to *Builder
	b.having = append(b.having, condition{
		clause: b.processClause(clause, args...),
		logic:  "AND",
	})
	return b
}

// OrderBy adds an ORDER BY clause
func (b *Builder) OrderBy(column, order string) *Builder { // Changed return type to *Builder
	if order == "" {
		order = "ASC"
	}
	b.orderBy = append(b.orderBy, orderClause{
		column: column,
		order:  strings.ToUpper(order),
	})
	return b
}

// OrderBySort adds ORDER BY clauses based on Sort structs
func (b *Builder) OrderBySort(sorts []Sort) *Builder { // Changed return type to *Builder
	for _, sort := range sorts {
		order := "ASC"
		if strings.ToLower(sort.Order) == "desc" {
			order = "DESC"
		}
		b.OrderBy(sort.Field, order)
	}
	return b
}

// Limit sets the LIMIT clause
func (b *Builder) Limit(limit int) *Builder { // Changed return type to *Builder
	b.limitVal = &limit
	return b
}

// Offset sets the OFFSET clause
func (b *Builder) Offset(offset int) *Builder { // Changed return type to *Builder
	b.offsetVal = &offset
	return b
}

// Paginate applies pagination
func (b *Builder) Paginate(pagination *Pagination) *Builder { // Changed return type to *Builder
	if pagination != nil {
		if pagination.Page <= 0 {
			pagination.Page = 1
		}
		if pagination.PageSize <= 0 {
			pagination.PageSize = 1
		}

		b.Limit(pagination.PageSize)
		b.Offset((pagination.Page - 1) * pagination.PageSize)
	}
	return b
}

// Insert starts an INSERT query
func (b *Builder) Insert(table string) *Builder { // Changed return type to *Builder
	b.queryType = QueryTypeInsert
	b.insertTable = table
	return b
}

// Columns sets the columns for INSERT
func (b *Builder) Columns(columns ...string) *Builder { // Changed return type to *Builder
	b.insertCols = columns
	return b
}

// Values adds values for INSERT
func (b *Builder) Values(values ...interface{}) *Builder { // Changed return type to *Builder
	b.insertVals = append(b.insertVals, values)
	return b
}

// SetMap sets values using a map for INSERT/UPDATE
func (b *Builder) SetMap(data map[string]interface{}) *Builder { // Changed return type to *Builder
	if b.queryType == QueryTypeInsert {
		columns := make([]string, 0, len(data))
		values := make([]interface{}, 0, len(data))

		for col, val := range data {
			columns = append(columns, col)
			values = append(values, val)
		}

		b.insertCols = columns
		b.insertVals = [][]interface{}{values}
	} else if b.queryType == QueryTypeUpdate {
		for col, val := range data {
			b.updateSets = append(b.updateSets, setClause{
				column: col,
				value:  val,
			})
		}
	}
	return b
}

// AutoMap automatically maps a struct to columns and values
func (b *Builder) AutoMap(entity interface{}) *Builder { // Changed return type to *Builder
	data := b.structToMap(entity)
	return b.SetMap(data)
}

// Update starts an UPDATE query
func (b *Builder) Update(table string) *Builder { // Changed return type to *Builder
	b.queryType = QueryTypeUpdate
	b.updateTable = table
	return b
}

// Set adds a SET clause for UPDATE
func (b *Builder) Set(column string, value interface{}) *Builder { // Changed return type to *Builder
	b.updateSets = append(b.updateSets, setClause{
		column: column,
		value:  value,
	})
	return b
}

// Delete starts a DELETE query
func (b *Builder) Delete(table string) *Builder { // Changed return type to *Builder
	b.queryType = QueryTypeDelete
	b.deleteTable = table
	return b
}

// ToSQL builds the final SQL query and returns it with arguments
func (b *Builder) ToSQL() (string, []interface{}, error) {
	switch b.queryType {
	case QueryTypeSelect:
		return b.buildSelect()
	case QueryTypeInsert:
		return b.buildInsert()
	case QueryTypeUpdate:
		return b.buildUpdate()
	case QueryTypeDelete:
		return b.buildDelete()
	default:
		return "", nil, NewQueryError("to_sql", ErrInvalidQuery)
	}
}

// Private helper methods

func (b *Builder) addArg(value interface{}) string {
	b.args = append(b.args, value)
	b.argIndex++
	return "?" // Using '?' for placeholder, common in Go's database/sql
}

func (b *Builder) processClause(clause string, args ...interface{}) string {
	processedClause := clause
	for _, arg := range args {
		idx := strings.Index(processedClause, "?")
		if idx == -1 {
			b.args = append(b.args, arg) // Add arg even if no placeholder, but SQL will be malformed
			continue
		}
		placeholder := b.addArg(arg)
		processedClause = processedClause[:idx] + placeholder + processedClause[idx+1:]
	}
	return processedClause
}

func (b *Builder) buildSelect() (string, []interface{}, error) {
	if b.fromTable == "" {
		return "", nil, NewQueryError("build_select", fmt.Errorf("FROM table is required"))
	}

	var query strings.Builder

	// SELECT clause
	query.WriteString("SELECT ")
	query.WriteString(strings.Join(b.selectCols, ", "))

	// FROM clause
	query.WriteString(" FROM ")
	query.WriteString(b.fromTable)

	// JOIN clauses
	for _, join := range b.joins {
		query.WriteString(" ")
		query.WriteString(join.joinType)
		query.WriteString(" ")
		query.WriteString(join.table)
		query.WriteString(" ON ")
		query.WriteString(join.on)
	}

	// WHERE clause
	if len(b.conditions) > 0 {
		query.WriteString(" WHERE ")
		for i, cond := range b.conditions {
			if i > 0 {
				query.WriteString(" ")
				query.WriteString(cond.logic)
				query.WriteString(" ")
			}
			query.WriteString(cond.clause)
		}
	}

	// GROUP BY clause
	if len(b.groupBy) > 0 {
		query.WriteString(" GROUP BY ")
		query.WriteString(strings.Join(b.groupBy, ", "))
	}

	// HAVING clause
	if len(b.having) > 0 {
		query.WriteString(" HAVING ")
		for i, cond := range b.having {
			if i > 0 {
				query.WriteString(" ")
				query.WriteString(cond.logic)
				query.WriteString(" ")
			}
			query.WriteString(cond.clause)
		}
	}

	// ORDER BY clause
	if len(b.orderBy) > 0 {
		query.WriteString(" ORDER BY ")
		orderClauses := make([]string, len(b.orderBy))
		for i, order := range b.orderBy {
			orderClauses[i] = fmt.Sprintf("%s %s", order.column, order.order)
		}
		query.WriteString(strings.Join(orderClauses, ", "))
	}

	// LIMIT clause
	if b.limitVal != nil {
		query.WriteString(" LIMIT ")
		query.WriteString(strconv.Itoa(*b.limitVal))
	}

	// OFFSET clause
	if b.offsetVal != nil {
		query.WriteString(" OFFSET ")
		query.WriteString(strconv.Itoa(*b.offsetVal))
	}

	return query.String(), b.args, nil
}

func (b *Builder) buildInsert() (string, []interface{}, error) {
	if b.insertTable == "" {
		return "", nil, NewQueryError("build_insert", fmt.Errorf("INSERT table is required"))
	}
	if len(b.insertCols) == 0 || len(b.insertVals) == 0 {
		return "", nil, NewQueryError("build_insert", fmt.Errorf("INSERT columns and values are required"))
	}

	var query strings.Builder

	// INSERT clause
	query.WriteString("INSERT INTO ")
	query.WriteString(b.insertTable)
	query.WriteString(" (")
	query.WriteString(strings.Join(b.insertCols, ", "))
	query.WriteString(") VALUES ")

	// VALUES clause
	valueClauses := make([]string, len(b.insertVals))
	for i, values := range b.insertVals {
		placeholders := make([]string, len(values))
		for j, val := range values {
			placeholders[j] = b.addArg(val)
		}
		valueClauses[i] = "(" + strings.Join(placeholders, ", ") + ")"
	}
	query.WriteString(strings.Join(valueClauses, ", "))

	return query.String(), b.args, nil
}

func (b *Builder) buildUpdate() (string, []interface{}, error) {
	if b.updateTable == "" {
		return "", nil, NewQueryError("build_update", fmt.Errorf("UPDATE table is required"))
	}
	if len(b.updateSets) == 0 {
		return "", nil, NewQueryError("build_update", fmt.Errorf("UPDATE SET clauses are required"))
	}

	var query strings.Builder

	// UPDATE clause
	query.WriteString("UPDATE ")
	query.WriteString(b.updateTable)
	query.WriteString(" SET ")

	// SET clause
	setClauses := make([]string, len(b.updateSets))
	for i, set := range b.updateSets {
		setClauses[i] = fmt.Sprintf("%s = %s", set.column, b.addArg(set.value))
	}
	query.WriteString(strings.Join(setClauses, ", "))

	// WHERE clause
	if len(b.conditions) > 0 {
		query.WriteString(" WHERE ")
		for i, cond := range b.conditions {
			if i > 0 {
				query.WriteString(" ")
				query.WriteString(cond.logic)
				query.WriteString(" ")
			}
			query.WriteString(cond.clause)
		}
	}

	return query.String(), b.args, nil
}

func (b *Builder) buildDelete() (string, []interface{}, error) {
	if b.deleteTable == "" {
		return "", nil, NewQueryError("build_delete", fmt.Errorf("DELETE table is required"))
	}

	var query strings.Builder

	// DELETE clause
	query.WriteString("DELETE FROM ")
	query.WriteString(b.deleteTable)

	// WHERE clause
	if len(b.conditions) > 0 {
		query.WriteString(" WHERE ")
		for i, cond := range b.conditions {
			if i > 0 {
				query.WriteString(" ")
				query.WriteString(cond.logic)
				query.WriteString(" ")
			}
			query.WriteString(cond.clause)
		}
	}

	return query.String(), b.args, nil
}

func (b *Builder) structToMap(obj interface{}) map[string]interface{} {
	data := make(map[string]interface{})
	val := reflect.ValueOf(obj)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := val.Field(i)

		// Handle embedded structs
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			embeddedMap := b.structToMap(fieldValue.Interface())
			for k, v := range embeddedMap {
				data[k] = v
			}
			continue
		}

		tag := field.Tag.Get("db")
		if tag == "" {
			tag = strings.ToLower(field.Name)
		}
		if tag == "-" {
			continue
		}

		// Handle time.Time specially
		if fieldValue.Type() == reflect.TypeOf(time.Time{}) {
			if t, ok := fieldValue.Interface().(time.Time); ok && !t.IsZero() {
				data[tag] = t
			}
		} else {
			data[tag] = fieldValue.Interface()
		}
	}
	return data
}

// queryBuilder implements QueryBuilder interface
type queryBuilder struct {
	// The 'builder Builder' field is not needed here as queryBuilder acts as a factory.
	// Each method on queryBuilder returns a *new* Builder instance.
}

// NewQueryBuilder creates a new query builder factory
func NewQueryBuilder() QueryBuilder {
	return &queryBuilder{}
}

// Select creates a new SELECT query builder
func (qb *queryBuilder) Select(columns ...string) SelectBuilder {
	return NewBuilder().Select(columns...)
}

// Count creates a new COUNT query builder
func (qb *queryBuilder) Count() SelectBuilder {
	return NewBuilder().Count()
}

// Insert creates a new INSERT query builder
func (qb *queryBuilder) Insert(table string) InsertBuilder {
	return NewBuilder().Insert(table)
}

// Update creates a new UPDATE query builder
func (qb *queryBuilder) Update(table string) UpdateBuilder {
	return NewBuilder().Update(table)
}

// Delete creates a new DELETE query builder
func (qb *queryBuilder) Delete(table string) DeleteBuilder {
	return NewBuilder().Delete(table)
}
