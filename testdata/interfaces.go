package testdata

import (
	"context"

	servicetypes "github.com/akhilmhdh/piccolo/testdata/pkg/types"
)

// piccolo: package testdata/pkg/service
// piccolo: struct UserService, OrderService
// piccolo: import-alias types servicetypes
// piccolo: method GetUser, CreateUser
// piccolo: method ProcessOrder
type ServiceInterface interface {
	// piccolo:start
	GetUser(ctx context.Context, id string) (*servicetypes.User, error)
	CreateUser(ctx context.Context, user *servicetypes.User) error
	ProcessOrder(ctx context.Context, order *servicetypes.Order) error
	// piccolo:end

	// User can add their own methods here
	CustomMethod() error
}

// piccolo: package testdata/pkg/service
// piccolo: struct UserService
// piccolo: import-alias types servicetypes
// piccolo: method DeleteUser
type UserOnlyInterface interface {
	DeleteUser(ctx context.Context, id string) error
}

// This interface has no piccolo directives
type RegularInterface interface {
	SomeMethod() error
}

// Dummy usage to avoid unused import error
var _ servicetypes.User
