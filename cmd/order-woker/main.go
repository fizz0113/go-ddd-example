package main

import (
	"context"

	"github.com/ian0113/go-ddd-example/internal/application"
	"github.com/ian0113/go-ddd-example/internal/domain/order"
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

	exchangeProvider := provider.NewExchangeProvider()

	orderRepository := postgres.NewOrderRepository(psql)
	orderService := order.NewService(orderRepository, exchangeProvider)
	orderApp := application.NewOrderApp(ctx, rbmq, orderService)

	err := rbmq.DeclareQueue("PaymentApp_CompletePay")
	if err != nil {
		panic(err)
	}
	err = rbmq.Subscribe("PaymentApp_CompletePay", func(m map[string]interface{}) error {
		id := m["order_id"].(string)
		_, err := orderApp.PayOrder(id)
		return err
	})
	if err != nil {
		panic(err)
	}

	err = rbmq.DeclareQueue("RefundApp_CompleteRefund")
	if err != nil {
		panic(err)
	}
	err = rbmq.Subscribe("RefundApp_CompleteRefund", func(m map[string]interface{}) error {
		id := m["order_id"].(string)
		_, err := orderApp.RefundOrder(id)
		return err
	})
	if err != nil {
		panic(err)
	}

	<-ctx.Done()
}
