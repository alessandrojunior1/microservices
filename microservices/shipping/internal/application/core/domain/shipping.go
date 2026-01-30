package domain

import "time"

type ShippingItem struct {
    ProductCode string `json:"product_code"`
    Quantity    int32  `json:"quantity"`
}

type Shipping struct {
    ID           int64          `json:"id"`
    OrderID      int64          `json:"order_id"`
    Status       string         `json:"status"`
    Items        []ShippingItem `json:"items"`
    DeliveryDays int32          `json:"delivery_days"`
    CreatedAt    int64          `json:"created_at"`
}

func NewShipping(orderID int64, items []ShippingItem) Shipping {
    totalQuantity := int32(0)
    for _, item := range items {
        totalQuantity += item.Quantity
    }

    // Prazo mínimo de 1 dia, +1 dia a cada 5 unidades
    deliveryDays := int32(1) + (totalQuantity / 5)

    return Shipping{
        OrderID:      orderID,
        Status:       "Pending",
        Items:        items,
        DeliveryDays: deliveryDays,
        CreatedAt:    time.Now().Unix(),
    }
}

func (s *Shipping) TotalQuantity() int32 {
    var total int32
    for _, item := range s.Items {
        total += item.Quantity
    }
    return total
}
