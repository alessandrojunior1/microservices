package main

import (
	"log"
	"github.com/alessandrojunior1/microservices/order/config"
	"github.com/alessandrojunior1/microservices/order/internal/adapters/db"
	"github.com/alessandrojunior1/microservices/order/internal/adapters/payment"
	"github.com/alessandrojunior1/microservices/order/internal/adapters/grpc"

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
	application := api.NewApplication(dbAdapter,paymentAdapter)

	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
	grpcAdapter.Run()
}