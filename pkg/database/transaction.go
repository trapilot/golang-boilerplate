package database

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
)

// Transaction represents a database transaction
type Transaction interface {
	Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row
	Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	Get(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	NamedExec(ctx context.Context, query string, arg interface{}) (sql.Result, error)
	Commit() error
	Rollback() error
}

// TransactionOptions represents options for database transactions
type TransactionOptions struct {
	Isolation sql.IsolationLevel `json:"isolation"`
	ReadOnly  bool               `json:"read_only"`
	Timeout   time.Duration      `json:"timeout"`
}

// transaction implements the infra.Transaction interface
type transaction struct {
	tx *sqlx.Tx
}

// transaction implements the infra.Transaction interface
func (t *transaction) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	rows, err := t.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, NewTransactionError("query", err)
	}
	return rows, nil
}

func (t *transaction) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return t.tx.QueryRowContext(ctx, query, args...)
}

func (t *transaction) Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	result, err := t.tx.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, NewTransactionError("exec", err)
	}
	return result, nil
}

func (t *transaction) Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	err := t.tx.SelectContext(ctx, dest, query, args...)
	if err != nil {
		return NewTransactionError("select", err)
	}
	return nil
}

func (t *transaction) Get(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	err := t.tx.GetContext(ctx, dest, query, args...)
	if err != nil {
		if err == sql.ErrNoRows {
			return NewTransactionError("get", ErrNotFound)
		}
		return NewTransactionError("get", err)
	}
	return nil
}

func (t *transaction) NamedExec(ctx context.Context, query string, arg interface{}) (sql.Result, error) {
	result, err := t.tx.NamedExecContext(ctx, query, arg)
	if err != nil {
		return nil, NewTransactionError("named_exec", err)
	}
	return result, nil
}

func (t *transaction) Commit() error {
	err := t.tx.Commit()
	if err != nil {
		return NewTransactionError("commit", err)
	}
	return nil
}

func (t *transaction) Rollback() error {
	err := t.tx.Rollback()
	if err != nil {
		return NewTransactionError("rollback", err)
	}
	return nil
}
