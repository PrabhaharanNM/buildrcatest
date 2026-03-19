package service

import "testing"

func TestGetData(t *testing.T) {
	data, err := GetData()
	if err != nil {
		t.Fatalf("GetData() returned error: %v", err)
	}
	if data.Version != "1.2.0" {
		t.Errorf("expected version 1.2.0, got %s", data.Version)
	}
	if data.TotalCount != 3 {
		t.Errorf("expected 3 items, got %d", data.TotalCount)
	}
	if len(data.Items) != data.TotalCount {
		t.Errorf("items length %d does not match totalCount %d", len(data.Items), data.TotalCount)
	}
}

func TestGetDataItemNames(t *testing.T) {
	data, err := GetData()
	if err != nil {
		t.Fatalf("GetData() returned error: %v", err)
	}
	expected := map[string]bool{
		"database-pool": true,
		"cache-layer":   true,
		"message-queue": true,
	}
	for _, item := range data.Items {
		if !expected[item.Name] {
			t.Errorf("unexpected item name: %s", item.Name)
		}
	}
}

func TestGetUsers(t *testing.T) {
	users := GetUsers()
	if len(users) != 3 {
		t.Errorf("expected 3 users, got %d", len(users))
	}
	if users[0].Username != "admin" {
		t.Errorf("expected first user to be admin, got %s", users[0].Username)
	}
}

func TestGetDataTimestamp(t *testing.T) {
	data, err := GetData()
	if err != nil {
		t.Fatalf("GetData() returned error: %v", err)
	}
	if data.Timestamp == "" {
		t.Error("expected non-empty timestamp")
	}
}
