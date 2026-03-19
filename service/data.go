package service

import "time"

// DataResponse represents the API response payload.
type DataResponse struct {
	Version     string   `json:"version"`
	Timestamp   string   `json:"timestamp"`
	Items       []Item   `json:"items"`
	TotalCount  int      `json:"totalCount"`
}

// Item represents a single data item.
type Item struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

// User represents a system user.
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// GetData returns the current data payload.
func GetData() (*DataResponse, error) {
	items := []Item{
		{ID: 1, Name: "database-pool", Value: "active"},
		{ID: 2, Name: "cache-layer", Value: "connected"},
		{ID: 3, Name: "message-queue", Value: "running"},
	}
	return &DataResponse{
		Version:    "1.2.0",
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Items:      items,
		TotalCount: len(items),
	}, nil
}

// GetUsers returns the list of system users.
func GetUsers() []User {
	return []User{
		{ID: 1, Username: "admin", Email: "admin@company.com", Role: "admin"},
		{ID: 2, Username: "developer", Email: "dev@company.com", Role: "developer"},
		{ID: 3, Username: "tester", Email: "qa@company.com", Role: "qa"},
	}
}
