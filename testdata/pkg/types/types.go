package types

// User represents a user in the system
type User struct {
	ID   string
	Name string
}

// Order represents an order
type Order struct {
	ID     string
	UserID string
	Total  float64
}
