package api

import (
    "log"

    "github.com/alessandrojunior1/microservices/order/internal/application/core/domain"
    "github.com/alessandrojunior1/microservices/order/internal/ports"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

type Application struct {
    db       ports.DBPort
    payment  ports.PaymentPort
    shipping ports.ShippingPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort, shipping ports.ShippingPort) *Application {
    return &Application{
        db:       db,
        payment:  payment,
        shipping: shipping,
    }
}

func (a *Application) PlaceOrder(order domain.Order) (domain.Order, error) {
    // Validação da quantidade total
    if order.TotalQuantity() > 50 {
        return domain.Order{}, status.Errorf(codes.InvalidArgument, "Pedido com mais de 50 itens não é permitido.")
    }

    // Validação dos itens no estoque
    err := a.validateStockItems(order.OrderItems)
    if err != nil {
        return domain.Order{}, err
    }

    // Salva o pedido
    err = a.db.Save(&order)
    if err != nil {
        return domain.Order{}, err
    }

    // Processa o pagamento
    paymentErr := a.payment.Charge(&order)
    if paymentErr != nil {
        return domain.Order{}, paymentErr
    }

    // Somente após pagamento com sucesso, cria o shipping
    deliveryDays, shippingErr := a.shipping.CreateShipping(&order)
    if shippingErr != nil {
        return domain.Order{}, shippingErr
    }

    log.Printf("Pedido %d criado com sucesso. Prazo de entrega: %d dias", order.ID, deliveryDays)

    return order, nil
}

// validateStockItems verifica se todos os itens do pedido existem no estoque
func (a *Application) validateStockItems(orderItems []domain.OrderItem) error {
    if len(orderItems) == 0 {
        return status.Errorf(codes.InvalidArgument, "O pedido deve conter pelo menos um item.")
    }

    // Coleta todos os códigos de produto
    var productCodes []string
    for _, item := range orderItems {
        productCodes = append(productCodes, item.ProductCode)
    }

    // Busca os itens no estoque
    stockItems, err := a.db.GetStockItems(productCodes)
    if err != nil {
        return status.Errorf(codes.Internal, "Erro ao verificar estoque: %v", err)
    }

    // Cria um mapa dos itens encontrados no estoque
    stockMap := make(map[string]domain.StockItem)
    for _, stockItem := range stockItems {
        stockMap[stockItem.ProductCode] = stockItem
    }

    // Verifica se cada item do pedido existe no estoque
    var notFoundItems []string
    for _, orderItem := range orderItems {
        if _, exists := stockMap[orderItem.ProductCode]; !exists {
            notFoundItems = append(notFoundItems, orderItem.ProductCode)
        }
    }

    // Se houver itens não encontrados, retorna erro
    if len(notFoundItems) > 0 {
        return status.Errorf(
            codes.NotFound,
            "Os seguintes itens não foram encontrados no estoque: %v",
            notFoundItems,
        )
    }

    return nil
}