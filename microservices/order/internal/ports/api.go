package ports

import "github.com/alessandrojunior1/microservices/order/internal/application/core/domain"

type APIPort interface {
	PlaceOrder(Order domain.Order) (domain.Order, error)
}