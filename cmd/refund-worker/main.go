package main

import (
	"context"

	"github.com/ian0113/go-ddd-example/internal/application"
	"github.com/ian0113/go-ddd-example/internal/domain/refund"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/eventbus"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/provider"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rbmqCfg := &eventbus.Config{
		Host:     "rabbitmq:5672",
		Username: "admin",
		Password: "admin",
		VHost:    "vhost_admin",
	}
	rbmq := eventbus.NewRabbitMQDirectExchange(ctx, rbmqCfg, "go-ddd-example")
	rbmq.Close()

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

	refundProvider := provider.NewRefundProvider()

	refundRepository := postgres.NewRefundRepository(psql)
	refundService := refund.NewService(refundRepository, refundProvider)
	refundApp := application.NewRefundApp(ctx, rbmq, refundService)

	err := rbmq.DeclareQueue("RefundApp_RequestRefund")
	if err != nil {
		panic(err)
	}
	err = rbmq.Subscribe("RefundApp_RequestRefund", func(m map[string]interface{}) error {
		id := m["order_id"].(string)
		_, err := refundApp.CompleteRefund(id)
		return err
	})
	if err != nil {
		panic(err)
	}

	<-ctx.Done()
}
