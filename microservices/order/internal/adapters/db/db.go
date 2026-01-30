package db

import (
	"fmt"

	"github.com/alessandrojunior1/microservices/order/internal/application/core/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	CustomerID int64
	Status     string
	OrderItems []OrderItem
}

type OrderItem struct {
	gorm.Model
	ProductCode string
	UnitPrice   float32
	Quantity    int32
	OrderID     uint
}

// Nova tabela para itens de estoque
type StockItem struct {
	gorm.Model
	ProductCode string `gorm:"type:varchar(100);uniqueIndex"`
	Name        string `gorm:"type:varchar(255)"`
	UnitPrice   float32
	Quantity    int32
}

type Adapter struct {
	db *gorm.DB
}

func NewAdapter(dataSourceUrl string) (*Adapter, error) {
	db, openErr := gorm.Open(mysql.Open(dataSourceUrl), &gorm.Config{})
	if openErr != nil {
		return nil, fmt.Errorf("db connection error: %v", openErr)
	}

	// Migração das tabelas incluindo StockItem
	err := db.AutoMigrate(&Order{}, &OrderItem{}, &StockItem{})
	if err != nil {
		return nil, fmt.Errorf("db migration error: %v", err)
	}

	return &Adapter{db: db}, nil
}

func (a Adapter) Get(id string) (domain.Order, error) {
	var orderEntity Order
	res := a.db.First(&orderEntity, id)
	var orderItems []domain.OrderItem
	for _, orderItem := range orderEntity.OrderItems {
		orderItems = append(orderItems, domain.OrderItem{
			ProductCode: orderItem.ProductCode,
			UnitPrice:   orderItem.UnitPrice,
			Quantity:    orderItem.Quantity,
		})
	}
	order := domain.Order{
		ID:         int64(orderEntity.ID),
		CustomerID: orderEntity.CustomerID,
		Status:     orderEntity.Status,
		OrderItems: orderItems,
		CreatedAt:  orderEntity.CreatedAt.UnixNano(),
	}
	return order, res.Error
}

func (a *Adapter) Save(order *domain.Order) error {
	var orderItems []OrderItem
	for _, item := range order.OrderItems {
		orderItems = append(orderItems, OrderItem{
			ProductCode: item.ProductCode,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}
	orderModel := Order{
		CustomerID: order.CustomerID,
		Status:     order.Status,
		OrderItems: orderItems,
	}
	res := a.db.Create(&orderModel)
	if res.Error == nil {
		order.ID = int64(orderModel.ID)
	}
	return res.Error
}

// GetStockItem busca um item de estoque pelo código do produto
func (a Adapter) GetStockItem(productCode string) (domain.StockItem, error) {
	var stockItem StockItem
	res := a.db.Where("product_code = ?", productCode).First(&stockItem)
	if res.Error != nil {
		return domain.StockItem{}, res.Error
	}
	return domain.StockItem{
		ID:          int64(stockItem.ID),
		ProductCode: stockItem.ProductCode,
		Name:        stockItem.Name,
		UnitPrice:   stockItem.UnitPrice,
		Quantity:    stockItem.Quantity,
	}, nil
}

// GetStockItems busca múltiplos itens de estoque pelos códigos dos produtos
func (a Adapter) GetStockItems(productCodes []string) ([]domain.StockItem, error) {
	var stockItems []StockItem
	res := a.db.Where("product_code IN ?", productCodes).Find(&stockItems)
	if res.Error != nil {
		return nil, res.Error
	}

	var result []domain.StockItem
	for _, item := range stockItems {
		result = append(result, domain.StockItem{
			ID:          int64(item.ID),
			ProductCode: item.ProductCode,
			Name:        item.Name,
			UnitPrice:   item.UnitPrice,
			Quantity:    item.Quantity,
		})
	}
	return result, nil
}
