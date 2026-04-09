package db

import (
	"testing"
)

func TestCreateAndListEntry(t *testing.T) {
	d := testDB(t)
	entry, err := d.CreateEntry(CreateEntryParams{
		Content: "Shipped new auth flow", EntryType: "win", Bucket: "execution", ImpactLevel: "org",
	})
	if err != nil {
		t.Fatalf("CreateEntry: %v", err)
	}
	if entry.ID == "" {
		t.Error("entry ID is empty")
	}
	if entry.Content != "Shipped new auth flow" {
		t.Errorf("content = %q, want %q", entry.Content, "Shipped new auth flow")
	}
	entries, err := d.ListEntries(ListEntriesParams{})
	if err != nil {
		t.Fatalf("ListEntries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("len(entries) = %d, want 1", len(entries))
	}
	if entries[0].ID != entry.ID {
		t.Error("listed entry ID doesn't match created entry")
	}
}

func TestListEntriesFilterByBucket(t *testing.T) {
	d := testDB(t)
	d.CreateEntry(CreateEntryParams{Content: "a", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	d.CreateEntry(CreateEntryParams{Content: "b", EntryType: "win", Bucket: "people-impact", ImpactLevel: "team"})
	bucket := "execution"
	entries, _ := d.ListEntries(ListEntriesParams{Bucket: &bucket})
	if len(entries) != 1 {
		t.Errorf("filtered len = %d, want 1", len(entries))
	}
}

func TestListEntriesExcludesDeleted(t *testing.T) {
	d := testDB(t)
	entry, _ := d.CreateEntry(CreateEntryParams{Content: "a", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	d.DeleteEntry(entry.ID)
	entries, _ := d.ListEntries(ListEntriesParams{})
	if len(entries) != 0 {
		t.Errorf("len = %d, want 0", len(entries))
	}
}

func TestUpdateEntry(t *testing.T) {
	d := testDB(t)
	entry, _ := d.CreateEntry(CreateEntryParams{Content: "old", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	newContent := "new"
	updated, err := d.UpdateEntry(entry.ID, UpdateEntryParams{Content: &newContent})
	if err != nil {
		t.Fatalf("UpdateEntry: %v", err)
	}
	if updated.Content != "new" {
		t.Errorf("content = %q, want %q", updated.Content, "new")
	}
}

func TestCreateEntryWithShoutout(t *testing.T) {
	d := testDB(t)
	person := "Alice"
	entry, err := d.CreateEntry(CreateEntryParams{
		Content: "Great work on the deploy", EntryType: "shoutout", Bucket: "people-impact",
		ImpactLevel: "team", ShoutoutPerson: &person,
	})
	if err != nil {
		t.Fatalf("CreateEntry: %v", err)
	}
	if entry.ShoutoutPerson == nil || *entry.ShoutoutPerson != "Alice" {
		t.Errorf("shoutout_person = %v, want Alice", entry.ShoutoutPerson)
	}
}

func TestDeleteEntry(t *testing.T) {
	d := testDB(t)
	entry, _ := d.CreateEntry(CreateEntryParams{Content: "a", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	err := d.DeleteEntry(entry.ID)
	if err != nil {
		t.Fatalf("DeleteEntry: %v", err)
	}
}

func TestListEntriesWithLimit(t *testing.T) {
	d := testDB(t)
	for i := 0; i < 5; i++ {
		d.CreateEntry(CreateEntryParams{Content: "entry", EntryType: "win", Bucket: "execution", ImpactLevel: "team"})
	}
	limit := 3
	entries, _ := d.ListEntries(ListEntriesParams{Limit: &limit})
	if len(entries) != 3 {
		t.Errorf("len = %d, want 3", len(entries))
	}
}
