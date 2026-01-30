package ports

import "github.com/alessandrojunior1/microservices/order/internal/application/core/domain"


type DBPort interface {
	Get(id string) (domain.Order, error)
	Save(*domain.Order) error
	GetStockItem(productCode string) (domain.StockItem, error)
    GetStockItems(productCodes []string) ([]domain.StockItem, error)
}
