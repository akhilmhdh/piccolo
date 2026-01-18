package api

import (
	"context"

	"github.com/example/myapp/internal/types"
)

// UserRepository defines the interface for user data access
// This interface pulls methods from UserService
//
// piccolo: package internal/service
// piccolo: struct UserService
// piccolo: method GetUser, GetUserByEmail
// piccolo: method CreateUser, DeleteUser
type UserRepository interface {
	// piccolo:start
	GetUser(ctx context.Context, id string) (*types.User, error)
	GetUserByEmail(ctx context.Context, email string) (*types.User, error)
	CreateUser(ctx context.Context, req *types.CreateUserRequest) (*types.User, error)
	DeleteUser(ctx context.Context, id string) error
	// piccolo:end
}

// OrderRepository defines the interface for order data access
// This interface pulls methods from OrderService
//
// piccolo: package internal/service
// piccolo: struct OrderService
// piccolo: method GetOrder, CreateOrder, CancelOrder
type OrderRepository interface {
	GetOrder(ctx context.Context, id string) (*types.Order, error)
	CreateOrder(ctx context.Context, req *types.CreateOrderRequest) (*types.Order, error)
	CancelOrder(ctx context.Context, id string) error
}

// CombinedService combines methods from multiple services
// Demonstrates pulling methods from different structs
//
// piccolo: package internal/service
// piccolo: struct UserService, OrderService, ProductService
// piccolo: method GetUser
// piccolo: method GetOrder
// piccolo: method GetProduct
type CombinedService interface {
	// piccolo:start
	GetUser(ctx context.Context, id string) (*types.User, error)
	GetOrder(ctx context.Context, id string) (*types.Order, error)
	GetProduct(ctx context.Context, id string) (*types.Product, error)
	// piccolo:end

	// Custom methods that are not generated
	HealthCheck(ctx context.Context) error
}

// Ensure types is used (to avoid unused import error before generation)
var (
	_ *types.User
	_ context.Context
)
