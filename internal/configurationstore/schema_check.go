package configurationstore

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
)

func checkSchema(ctx context.Context, tx *sql.Tx) error {
	version, err := readSchemaVersion(ctx, tx)
	if err != nil {
		return err
	}
	definition := schema
	switch version {
	case schemaVersion:
	case operatorSchemaVersion:
		definition += operatorSchema
	case runtimeSchemaVersion:
		definition += operatorSchema + runtimeSchema
	case recoverySchemaVersion:
		definition += operatorSchema + runtimeInstanceSchema + recoveryAttemptsSchema() + runtimeCommandSchema + recoveryRecordsSchema
	default:
		return errors.New("unsupported configuration database schema")
	}
	var expected []string
	for statement := range strings.SplitSeq(definition, ";") {
		normalized := strings.Join(strings.Fields(statement), " ")
		if strings.HasPrefix(normalized, "CREATE ") {
			expected = append(expected, normalized)
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT sql FROM sqlite_schema WHERE name NOT GLOB 'sqlite_*' AND sql IS NOT NULL")
	if err != nil {
		return err
	}
	defer rows.Close()

	var actual []string
	for rows.Next() {
		var statement string
		if err := rows.Scan(&statement); err != nil {
			return err
		}
		actual = append(actual, strings.Join(strings.Fields(statement), " "))
	}
	if err := rows.Err(); err != nil {
		return err
	}
	slices.Sort(expected)
	slices.Sort(actual)
	if !slices.Equal(expected, actual) {
		return errors.New("configuration database schema objects do not match the declared schema")
	}

	var consistent bool
	err = tx.QueryRowContext(ctx, `SELECT
		(SELECT count(*) FROM counters) = 3
		AND (SELECT last_id FROM counters WHERE kind='workspace') >=
			coalesce((SELECT max(id) FROM workspaces), zeroblob(8))
		AND (SELECT last_id FROM counters WHERE kind='configuration') >=
			coalesce((SELECT max(id) FROM configurations), zeroblob(8))
		AND (SELECT last_id FROM counters WHERE kind='version') >=
			coalesce((SELECT max(id) FROM versions), zeroblob(8))
		AND NOT EXISTS (SELECT 1 FROM versions AS v JOIN configurations AS c
			ON c.id=v.configuration_id WHERE v.number>c.last_number)`).Scan(&consistent)
	if err != nil {
		return err
	}
	if !consistent {
		return errors.New("configuration database counters are inconsistent with stored records")
	}
	return nil
}
