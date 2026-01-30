package db

import (
    "context"
    "fmt"
    "github.com/alessandrojunior1/microservices/shipping/internal/application/core/domain"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
)

type Shipping struct {
    gorm.Model
    OrderID      int64
    Status       string
    DeliveryDays int32
}

type Adapter struct {
    db *gorm.DB
}

func NewAdapter(dataSourceUrl string) (*Adapter, error) {
    db, openErr := gorm.Open(mysql.Open(dataSourceUrl), &gorm.Config{})
    if openErr != nil {
        return nil, fmt.Errorf("db connection error: %v", openErr)
    }

    err := db.AutoMigrate(&Shipping{})
    if err != nil {
        return nil, fmt.Errorf("db migration error: %v", err)
    }

    return &Adapter{db: db}, nil
}

func (a Adapter) Get(ctx context.Context, id int64) (domain.Shipping, error) {
    var shippingEntity Shipping
    res := a.db.WithContext(ctx).First(&shippingEntity, id)
    return domain.Shipping{
        ID:           int64(shippingEntity.ID),
        OrderID:      shippingEntity.OrderID,
        Status:       shippingEntity.Status,
        DeliveryDays: shippingEntity.DeliveryDays,
    }, res.Error
}

func (a Adapter) Save(ctx context.Context, shipping *domain.Shipping) error {
    shippingEntity := Shipping{
        OrderID:      shipping.OrderID,
        Status:       shipping.Status,
        DeliveryDays: shipping.DeliveryDays,
    }
    res := a.db.WithContext(ctx).Create(&shippingEntity)
    if res.Error == nil {
        shipping.ID = int64(shippingEntity.ID)
    }
    return res.Error
}