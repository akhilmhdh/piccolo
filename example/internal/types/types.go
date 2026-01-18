package types

import "time"

// User represents a user in the system
type User struct {
	ID        string
	Email     string
	Name      string
	CreatedAt time.Time
}

// Product represents a product in the catalog
type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Stock       int
}

// Order represents a customer order
type Order struct {
	ID        string
	UserID    string
	Items     []OrderItem
	Total     float64
	Status    string
	CreatedAt time.Time
}

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID string
	Quantity  int
	Price     float64
}

// CreateUserRequest is the request to create a user
type CreateUserRequest struct {
	Email string
	Name  string
}

// CreateOrderRequest is the request to create an order
type CreateOrderRequest struct {
	UserID string
	Items  []OrderItem
}
