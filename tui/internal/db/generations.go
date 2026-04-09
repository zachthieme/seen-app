package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Generation struct {
	ID             string
	Type           string
	DateRangeStart *string
	DateRangeEnd   *string
	Quarter        *string
	Year           *int
	Month          *int
	ContentHash    *string
	Output         string
	CreatedAt      string
}

type SaveGenerationParams struct {
	Type           string
	DateRangeStart string
	DateRangeEnd   string
	Quarter        string
	Year           int
	Month          *int
	ContentHash    string
	Output         string
}

type GetGenerationParams struct {
	Type    string
	Quarter *string
	Year    *int
	Month   *int
}

func (d *DB) SaveGeneration(p SaveGenerationParams) (string, error) {
	id := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)

	var drs, dre, q, ch sql.NullString
	var y, m sql.NullInt64

	if p.DateRangeStart != "" {
		drs = sql.NullString{String: p.DateRangeStart, Valid: true}
	}
	if p.DateRangeEnd != "" {
		dre = sql.NullString{String: p.DateRangeEnd, Valid: true}
	}
	if p.Quarter != "" {
		q = sql.NullString{String: p.Quarter, Valid: true}
	}
	if p.Year != 0 {
		y = sql.NullInt64{Int64: int64(p.Year), Valid: true}
	}
	if p.Month != nil {
		m = sql.NullInt64{Int64: int64(*p.Month), Valid: true}
	}
	if p.ContentHash != "" {
		ch = sql.NullString{String: p.ContentHash, Valid: true}
	}

	_, err := d.db.Exec(
		`INSERT INTO generations (id, type, date_range_start, date_range_end, quarter, year, month, content_hash, output, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, p.Type, drs, dre, q, y, m, ch, p.Output, now,
	)
	if err != nil {
		return "", fmt.Errorf("save generation: %w", err)
	}
	return id, nil
}

func (d *DB) GetGeneration(p GetGenerationParams) (*Generation, error) {
	query := "SELECT id, type, date_range_start, date_range_end, quarter, year, month, content_hash, output, created_at FROM generations WHERE type = ?"
	args := []any{p.Type}

	if p.Quarter != nil {
		query += " AND quarter = ?"
		args = append(args, *p.Quarter)
	}
	if p.Year != nil {
		query += " AND year = ?"
		args = append(args, *p.Year)
	}
	if p.Month != nil {
		query += " AND month = ?"
		args = append(args, *p.Month)
	}

	query += " ORDER BY created_at DESC LIMIT 1"

	var g Generation
	err := d.db.QueryRow(query, args...).Scan(
		&g.ID, &g.Type, &g.DateRangeStart, &g.DateRangeEnd,
		&g.Quarter, &g.Year, &g.Month, &g.ContentHash, &g.Output, &g.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get generation: %w", err)
	}
	return &g, nil
}

func (d *DB) UpdateGenerationOutput(id, output string) error {
	_, err := d.db.Exec("UPDATE generations SET output = ? WHERE id = ?", output, id)
	return err
}
