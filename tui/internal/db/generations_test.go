package db

import "testing"

func TestSaveAndGetGeneration(t *testing.T) {
	d := testDB(t)
	month := 1
	id, err := d.SaveGeneration(SaveGenerationParams{
		Type: "brag_month", Quarter: "Q1", Year: 2026, Month: &month,
		ContentHash: "abc123", Output: "Generated brag doc content",
	})
	if err != nil {
		t.Fatalf("SaveGeneration: %v", err)
	}
	if id == "" {
		t.Error("id is empty")
	}
	year := 2026
	gen, err := d.GetGeneration(GetGenerationParams{Type: "brag_month", Year: &year, Month: &month})
	if err != nil {
		t.Fatalf("GetGeneration: %v", err)
	}
	if gen == nil {
		t.Fatal("generation is nil")
	}
	if gen.Output != "Generated brag doc content" {
		t.Errorf("output = %q", gen.Output)
	}
}

func TestGetGenerationMissing(t *testing.T) {
	d := testDB(t)
	quarter := "Q1"
	year := 2026
	gen, err := d.GetGeneration(GetGenerationParams{Type: "quarterly", Quarter: &quarter, Year: &year})
	if err != nil {
		t.Fatalf("GetGeneration: %v", err)
	}
	if gen != nil {
		t.Error("expected nil for missing generation")
	}
}

func TestUpdateGenerationOutput(t *testing.T) {
	d := testDB(t)
	id, _ := d.SaveGeneration(SaveGenerationParams{Type: "quarterly", Quarter: "Q1", Year: 2026, Output: "original"})
	err := d.UpdateGenerationOutput(id, "updated")
	if err != nil {
		t.Fatalf("UpdateGenerationOutput: %v", err)
	}
	quarter := "Q1"
	year := 2026
	gen, _ := d.GetGeneration(GetGenerationParams{Type: "quarterly", Quarter: &quarter, Year: &year})
	if gen.Output != "updated" {
		t.Errorf("output = %q, want updated", gen.Output)
	}
}
