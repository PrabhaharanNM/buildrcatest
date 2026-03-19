//go:build fail_test

package service

import "testing"

// This test file intentionally fails when built with -tags=fail_test.
// It overrides the expected data contract to simulate a test regression.

func TestGetDataVersionContract(t *testing.T) {
	data, err := GetData()
	if err != nil {
		t.Fatalf("GetData() returned error: %v", err)
	}
	// Intentionally wrong expectation — version is "1.2.0" but we expect "2.0.0"
	if data.Version != "2.0.0" {
		t.Errorf("REGRESSION: API contract broken! Expected version 2.0.0, got %s. "+
			"The version was changed without updating the API consumer contract.", data.Version)
	}
}

func TestGetUsersCountContract(t *testing.T) {
	users := GetUsers()
	// Intentionally wrong — expects 5 users but only 3 exist
	if len(users) != 5 {
		t.Errorf("REGRESSION: Expected 5 users per SLA, got %d. "+
			"User provisioning may be broken.", len(users))
	}
}
