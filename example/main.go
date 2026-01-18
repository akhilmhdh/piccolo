package main

import (
	"context"
	"fmt"

	"github.com/example/myapp/api"
	"github.com/example/myapp/internal/service"
)

func main() {
	// Create services
	userSvc := service.NewUserService()
	orderSvc := service.NewOrderService()

	// Services implement the generated interfaces
	var userRepo api.UserRepository = userSvc
	var orderRepo api.OrderRepository = orderSvc

	// Use the interfaces
	ctx := context.Background()

	user, _ := userRepo.GetUser(ctx, "123")
	fmt.Printf("User: %v\n", user)

	order, _ := orderRepo.GetOrder(ctx, "456")
	fmt.Printf("Order: %v\n", order)
}
