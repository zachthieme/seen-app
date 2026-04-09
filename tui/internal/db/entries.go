package db

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Entry struct {
	ID             string
	Content        string
	EntryType      string
	Bucket         string
	ImpactLevel    string
	CreatedAt      string
	ArchivedAt     *string
	DeletedAt      *string
	ShoutoutPerson *string
}

type CreateEntryParams struct {
	Content        string
	EntryType      string
	Bucket         string
	ImpactLevel    string
	ShoutoutPerson *string
}

type UpdateEntryParams struct {
	Content        *string
	EntryType      *string
	Bucket         *string
	ImpactLevel    *string
	ShoutoutPerson *string
}

type ListEntriesParams struct {
	Bucket *string
	Limit  *int
}

func (d *DB) CreateEntry(p CreateEntryParams) (Entry, error) {
	id := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := d.db.Exec(
		`INSERT INTO entries (id, content, entry_type, bucket, impact_level, shoutout_person, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, p.Content, p.EntryType, p.Bucket, p.ImpactLevel, p.ShoutoutPerson, now,
	)
	if err != nil {
		return Entry{}, fmt.Errorf("insert entry: %w", err)
	}

	return d.getEntry(id)
}

func (d *DB) ListEntries(p ListEntriesParams) ([]Entry, error) {
	query := "SELECT id, content, entry_type, bucket, impact_level, created_at, archived_at, deleted_at, shoutout_person FROM entries WHERE deleted_at IS NULL AND archived_at IS NULL"
	var args []any

	if p.Bucket != nil {
		query += " AND bucket = ?"
		args = append(args, *p.Bucket)
	}

	query += " ORDER BY created_at DESC"

	if p.Limit != nil {
		query += " LIMIT ?"
		args = append(args, *p.Limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Content, &e.EntryType, &e.Bucket, &e.ImpactLevel, &e.CreatedAt, &e.ArchivedAt, &e.DeletedAt, &e.ShoutoutPerson); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (d *DB) UpdateEntry(id string, p UpdateEntryParams) (Entry, error) {
	var sets []string
	var args []any

	if p.Content != nil {
		sets = append(sets, "content = ?")
		args = append(args, *p.Content)
	}
	if p.EntryType != nil {
		sets = append(sets, "entry_type = ?")
		args = append(args, *p.EntryType)
	}
	if p.Bucket != nil {
		sets = append(sets, "bucket = ?")
		args = append(args, *p.Bucket)
	}
	if p.ImpactLevel != nil {
		sets = append(sets, "impact_level = ?")
		args = append(args, *p.ImpactLevel)
	}
	if p.ShoutoutPerson != nil {
		sets = append(sets, "shoutout_person = ?")
		args = append(args, *p.ShoutoutPerson)
	}

	if len(sets) == 0 {
		return d.getEntry(id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE entries SET %s WHERE id = ?", strings.Join(sets, ", "))
	if _, err := d.db.Exec(query, args...); err != nil {
		return Entry{}, fmt.Errorf("update entry: %w", err)
	}

	return d.getEntry(id)
}

func (d *DB) DeleteEntry(id string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := d.db.Exec("UPDATE entries SET deleted_at = ? WHERE id = ?", now, id)
	return err
}

func (d *DB) getEntry(id string) (Entry, error) {
	var e Entry
	err := d.db.QueryRow(
		"SELECT id, content, entry_type, bucket, impact_level, created_at, archived_at, deleted_at, shoutout_person FROM entries WHERE id = ?", id,
	).Scan(&e.ID, &e.Content, &e.EntryType, &e.Bucket, &e.ImpactLevel, &e.CreatedAt, &e.ArchivedAt, &e.DeletedAt, &e.ShoutoutPerson)
	if err != nil {
		return Entry{}, fmt.Errorf("get entry %s: %w", id, err)
	}
	return e, nil
}

func (d *DB) ListEntriesByDateRange(start, end string) ([]Entry, error) {
	rows, err := d.db.Query(
		`SELECT id, content, entry_type, bucket, impact_level, created_at, archived_at, deleted_at, shoutout_person
		 FROM entries
		 WHERE deleted_at IS NULL AND archived_at IS NULL
		   AND created_at >= ? AND created_at < ?
		 ORDER BY created_at DESC`,
		start, end,
	)
	if err != nil {
		return nil, fmt.Errorf("list entries by date range: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Content, &e.EntryType, &e.Bucket, &e.ImpactLevel, &e.CreatedAt, &e.ArchivedAt, &e.DeletedAt, &e.ShoutoutPerson); err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (d *DB) ArchiveOldEntries(days int) (int64, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
	now := time.Now().UTC().Format(time.RFC3339)
	result, err := d.db.Exec(
		"UPDATE entries SET archived_at = ? WHERE archived_at IS NULL AND deleted_at IS NULL AND created_at < ?",
		now, cutoff,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
