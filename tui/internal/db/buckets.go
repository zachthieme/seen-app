package db

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type Bucket struct {
	ID                string
	Name              string
	PromoCriteriaHint string
	SortOrder         int
}

type UpdateBucketParams struct {
	Name              *string
	PromoCriteriaHint *string
	SortOrder         *int
}

func (d *DB) ListBuckets() ([]Bucket, error) {
	rows, err := d.db.Query("SELECT id, name, COALESCE(promo_criteria_hint, ''), sort_order FROM buckets ORDER BY sort_order, name")
	if err != nil {
		return nil, fmt.Errorf("list buckets: %w", err)
	}
	defer rows.Close()
	var buckets []Bucket
	for rows.Next() {
		var b Bucket
		if err := rows.Scan(&b.ID, &b.Name, &b.PromoCriteriaHint, &b.SortOrder); err != nil {
			return nil, fmt.Errorf("scan bucket: %w", err)
		}
		buckets = append(buckets, b)
	}
	return buckets, rows.Err()
}

func (d *DB) CreateBucket(name string, hint *string) (Bucket, error) {
	id := uuid.New().String()
	var maxOrder int
	d.db.QueryRow("SELECT COALESCE(MAX(sort_order), 0) FROM buckets").Scan(&maxOrder)
	hintVal := ""
	if hint != nil {
		hintVal = *hint
	}
	_, err := d.db.Exec(
		"INSERT INTO buckets (id, name, promo_criteria_hint, sort_order) VALUES (?, ?, ?, ?)",
		id, name, hintVal, maxOrder+1,
	)
	if err != nil {
		return Bucket{}, fmt.Errorf("insert bucket: %w", err)
	}
	return Bucket{ID: id, Name: name, PromoCriteriaHint: hintVal, SortOrder: maxOrder + 1}, nil
}

func (d *DB) UpdateBucket(id string, p UpdateBucketParams) (Bucket, error) {
	var sets []string
	var args []any
	if p.Name != nil {
		sets = append(sets, "name = ?")
		args = append(args, *p.Name)
	}
	if p.PromoCriteriaHint != nil {
		sets = append(sets, "promo_criteria_hint = ?")
		args = append(args, *p.PromoCriteriaHint)
	}
	if p.SortOrder != nil {
		sets = append(sets, "sort_order = ?")
		args = append(args, *p.SortOrder)
	}
	if len(sets) == 0 {
		return d.getBucket(id)
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE buckets SET %s WHERE id = ?", strings.Join(sets, ", "))
	if _, err := d.db.Exec(query, args...); err != nil {
		return Bucket{}, fmt.Errorf("update bucket: %w", err)
	}
	return d.getBucket(id)
}

func (d *DB) DeleteBucket(id string) error {
	var count int
	d.db.QueryRow("SELECT COUNT(*) FROM entries WHERE bucket = ? AND deleted_at IS NULL", id).Scan(&count)
	if count > 0 {
		return fmt.Errorf("cannot delete bucket: %d active entries use it", count)
	}
	_, err := d.db.Exec("DELETE FROM buckets WHERE id = ?", id)
	return err
}

func (d *DB) getBucket(id string) (Bucket, error) {
	var b Bucket
	err := d.db.QueryRow("SELECT id, name, COALESCE(promo_criteria_hint, ''), sort_order FROM buckets WHERE id = ?", id).
		Scan(&b.ID, &b.Name, &b.PromoCriteriaHint, &b.SortOrder)
	if err != nil {
		return Bucket{}, fmt.Errorf("get bucket %s: %w", id, err)
	}
	return b, nil
}

func (d *DB) BucketNameMap() (map[string]string, error) {
	buckets, err := d.ListBuckets()
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(buckets))
	for _, b := range buckets {
		m[b.ID] = b.Name
	}
	return m, nil
}
