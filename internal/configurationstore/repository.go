package configurationstore

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"
)

type repository struct {
	ctx context.Context
	tx  *sql.Tx
}

type scanner interface {
	Scan(...any) error
}

func key(value uint64) []byte {
	return binary.BigEndian.AppendUint64(nil, value)
}

func decodeKey(data []byte) (uint64, error) {
	if len(data) != 8 {
		return 0, errors.New("invalid storage identifier size")
	}
	return binary.BigEndian.Uint64(data), nil
}

func (r repository) allocateID(kind string) (uint64, error) {
	var stored []byte
	if err := r.tx.QueryRowContext(r.ctx, "SELECT last_id FROM counters WHERE kind=?", kind).Scan(&stored); err != nil {
		return 0, err
	}
	id, err := decodeKey(stored)
	if err != nil {
		return 0, err
	}
	if id == math.MaxUint64 {
		return 0, fmt.Errorf("%s identifier range exhausted", kind)
	}
	id++
	_, err = r.tx.ExecContext(r.ctx, "UPDATE counters SET last_id=? WHERE kind=?", key(id), kind)
	return id, err
}

func listRows[T any](r repository, query string, scan func(scanner) (T, error), args ...any) ([]T, error) {
	rows, err := r.tx.QueryContext(r.ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]T, 0)
	for rows.Next() {
		value, err := scan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func requireRow(result sql.Result, err error, missing error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return missing
	}
	return err
}

func readTimes(created, updated string) (time.Time, time.Time, error) {
	c, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	u, err := time.Parse(time.RFC3339Nano, updated)
	return c, u, err
}
