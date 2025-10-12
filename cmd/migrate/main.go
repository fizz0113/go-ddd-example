package main

import (
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres/model"
)

func main() {
	psqlCfg := &postgres.Config{
		HostName: "postgres",
		HostPort: 5432,
		Username: "admin",
		Password: "admin",
		Database: "defaultdb",
	}
	psql := postgres.NewClient(psqlCfg)
	sqlDB, _ := psql.DB()
	defer sqlDB.Close()

	err := psql.AutoMigrate(
		&model.OrderModel{},
		&model.OrderItemModel{},
		&model.PaymentModel{},
		&model.RefundModel{},
	)
	if err != nil {
		panic(err)
	}
}
