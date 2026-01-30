package main

import (
    "log"

    "github.com/alessandrojunior1/microservices/shipping/config"
    "github.com/alessandrojunior1/microservices/shipping/internal/adapters/db"
    "github.com/alessandrojunior1/microservices/shipping/internal/adapters/grpc"
    "github.com/alessandrojunior1/microservices/shipping/internal/application/core/api"
)

func main() {
    dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
    if err != nil {
        log.Fatalf("Failed to connect to database. Error: %v", err)
    }

    application := api.NewApplication(dbAdapter)

    grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
    grpcAdapter.Run()
}