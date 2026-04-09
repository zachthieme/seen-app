package db

import "testing"

func TestSetAndGetSetting(t *testing.T) {
	d := testDB(t)
	err := d.SetSetting("user_name", "Alice")
	if err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	val, err := d.GetSetting("user_name")
	if err != nil {
		t.Fatalf("GetSetting: %v", err)
	}
	if val != "Alice" {
		t.Errorf("value = %q, want Alice", val)
	}
}

func TestGetSettingMissing(t *testing.T) {
	d := testDB(t)
	val, err := d.GetSetting("nonexistent")
	if err != nil {
		t.Fatalf("GetSetting: %v", err)
	}
	if val != "" {
		t.Errorf("value = %q, want empty string", val)
	}
}

func TestSetSettingUpserts(t *testing.T) {
	d := testDB(t)
	d.SetSetting("key", "v1")
	d.SetSetting("key", "v2")
	val, _ := d.GetSetting("key")
	if val != "v2" {
		t.Errorf("value = %q, want v2", val)
	}
}

func TestGetAllSettings(t *testing.T) {
	d := testDB(t)
	d.SetSetting("user_name", "Alice")
	d.SetSetting("ai_provider", "ollama")
	all, err := d.GetAllSettings()
	if err != nil {
		t.Fatalf("GetAllSettings: %v", err)
	}
	if all["user_name"] != "Alice" {
		t.Errorf("user_name = %q, want Alice", all["user_name"])
	}
	if all["ai_provider"] != "ollama" {
		t.Errorf("ai_provider = %q, want ollama", all["ai_provider"])
	}
}
