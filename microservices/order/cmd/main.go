package main

import (
    "log"
    "github.com/alessandrojunior1/microservices/order/config"
    "github.com/alessandrojunior1/microservices/order/internal/adapters/db"
    "github.com/alessandrojunior1/microservices/order/internal/adapters/grpc"
    "github.com/alessandrojunior1/microservices/order/internal/adapters/payment"
    "github.com/alessandrojunior1/microservices/order/internal/adapters/shipping"
    "github.com/alessandrojunior1/microservices/order/internal/application/core/api"
)

func main() {
    dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
    if err != nil {
        log.Fatalf("failed to connect to database. Error %v", err)
    }

    paymentAdapter, err := payment.NewAdapter(config.GetPaymentServiceUrl())
    if err != nil {
        log.Fatalf("failed to connect to payment service. Error %v", err)
    }

    shippingAdapter, err := shipping.NewAdapter(config.GetShippingServiceUrl())
    if err != nil {
        log.Fatalf("failed to connect to shipping service. Error %v", err)
    }

    // Agora passando os 3 parâmetros necessários
    application := api.NewApplication(dbAdapter, paymentAdapter, shippingAdapter)

    grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
    grpcAdapter.Run()
}