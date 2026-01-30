package grpc

import (
    "context"
    "github.com/alessandrojunior1/microservices-proto/golang/shipping"
    "github.com/alessandrojunior1/microservices/shipping/internal/application/core/domain"
    log "github.com/sirupsen/logrus"
)

func (a Adapter) Create(ctx context.Context, request *shipping.CreateShippingRequest) (*shipping.CreateShippingResponse, error) {
    log.WithContext(ctx).Info("Creating shipping...")

    var items []domain.ShippingItem
    for _, item := range request.Items {
        items = append(items, domain.ShippingItem{
            ProductCode: item.ProductCode,
            Quantity:    item.Quantity,
        })
    }

    newShipping := domain.NewShipping(request.OrderId, items)
    result, err := a.api.CreateShipping(ctx, newShipping)
    if err != nil {
        return nil, err
    }

    return &shipping.CreateShippingResponse{
        ShippingId:   result.ID,
        DeliveryDays: result.DeliveryDays,
    }, nil
}