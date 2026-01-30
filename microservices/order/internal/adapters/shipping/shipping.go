package shipping

import (
    "context"
    "log"
    "time"

    grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
    "github.com/alessandrojunior1/microservices-proto/golang/shipping"
    "github.com/alessandrojunior1/microservices/order/internal/application/core/domain"
    "google.golang.org/grpc"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type Adapter struct {
    shipping shipping.ShippingClient
}

func NewAdapter(shippingServiceUrl string) (*Adapter, error) {
    var opts []grpc.DialOption
    opts = append(opts,
        grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor(
            grpc_retry.WithCodes(codes.Unavailable, codes.ResourceExhausted),
            grpc_retry.WithMax(5),
            grpc_retry.WithBackoff(grpc_retry.BackoffLinear(time.Second)),
        )))
    opts = append(opts, grpc.WithInsecure())
    conn, err := grpc.Dial(shippingServiceUrl, opts...)
    if err != nil {
        return nil, err
    }
    client := shipping.NewShippingClient(conn)
    return &Adapter{shipping: client}, nil
}

func (a *Adapter) CreateShipping(order *domain.Order) (int32, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    var items []*shipping.ShippingItem
    for _, item := range order.OrderItems {
        items = append(items, &shipping.ShippingItem{
            ProductCode: item.ProductCode,
            Quantity:    item.Quantity,
        })
    }

    response, err := a.shipping.Create(ctx, &shipping.CreateShippingRequest{
        OrderId: order.ID,
        Items:   items,
    })

    if err != nil {
        if st, ok := status.FromError(err); ok && st.Code() == codes.DeadlineExceeded {
            log.Printf("Erro: Deadline excedido ao chamar o serviço Shipping para o pedido %d.", order.ID)
        }
        return 0, err
    }

    return response.DeliveryDays, nil
}