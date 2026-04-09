package db

import "testing"

func TestListBuckets(t *testing.T) {
	d := testDB(t)
	buckets, err := d.ListBuckets()
	if err != nil {
		t.Fatalf("ListBuckets: %v", err)
	}
	if len(buckets) != 6 {
		t.Errorf("len = %d, want 6", len(buckets))
	}
	if buckets[0].Name != "Technical Scope & Influence" {
		t.Errorf("first bucket = %q, want Technical Scope & Influence", buckets[0].Name)
	}
}

func TestCreateBucket(t *testing.T) {
	d := testDB(t)
	hint := "Custom hint"
	bucket, err := d.CreateBucket("Custom Bucket", &hint)
	if err != nil {
		t.Fatalf("CreateBucket: %v", err)
	}
	if bucket.Name != "Custom Bucket" {
		t.Errorf("name = %q, want Custom Bucket", bucket.Name)
	}
	if bucket.SortOrder != 7 {
		t.Errorf("sort_order = %d, want 7", bucket.SortOrder)
	}
}

func TestUpdateBucket(t *testing.T) {
	d := testDB(t)
	buckets, _ := d.ListBuckets()
	id := buckets[0].ID
	newName := "Renamed"
	updated, err := d.UpdateBucket(id, UpdateBucketParams{Name: &newName})
	if err != nil {
		t.Fatalf("UpdateBucket: %v", err)
	}
	if updated.Name != "Renamed" {
		t.Errorf("name = %q, want Renamed", updated.Name)
	}
}

func TestDeleteBucketWithNoEntries(t *testing.T) {
	d := testDB(t)
	hint := "test"
	bucket, _ := d.CreateBucket("Deletable", &hint)
	err := d.DeleteBucket(bucket.ID)
	if err != nil {
		t.Fatalf("DeleteBucket: %v", err)
	}
}

func TestDeleteBucketWithEntriesFails(t *testing.T) {
	d := testDB(t)
	d.CreateEntry(CreateEntryParams{Content: "test", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	err := d.DeleteBucket("execution")
	if err == nil {
		t.Error("expected error deleting bucket with entries")
	}
}

func TestBucketNameMap(t *testing.T) {
	d := testDB(t)
	m, err := d.BucketNameMap()
	if err != nil {
		t.Fatalf("BucketNameMap: %v", err)
	}
	if m["execution"] != "Execution & Delivery" {
		t.Errorf("execution = %q, want Execution & Delivery", m["execution"])
	}
}
