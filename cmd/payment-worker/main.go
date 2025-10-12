package main

import (
	"context"

	"github.com/ian0113/go-ddd-example/internal/application"
	"github.com/ian0113/go-ddd-example/internal/domain/common"
	"github.com/ian0113/go-ddd-example/internal/domain/payment"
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

	paymentProvider := provider.NewPaymentProvider()

	paymentRepository := postgres.NewPaymentRepository(psql)
	paymentService := payment.NewService(paymentRepository, paymentProvider)
	paymentApp := application.NewPaymentApp(ctx, rbmq, paymentService)

	err := rbmq.DeclareQueue("PaymentApp_RequestPay")
	if err != nil {
		panic(err)
	}
	err = rbmq.Subscribe("PaymentApp_RequestPay", func(m map[string]interface{}) error {
		id := m["order_id"].(string)
		currency := m["currency"].(common.Money)
		_, err := paymentApp.CompletePay(id, currency)
		return err
	})
	if err != nil {
		panic(err)
	}

	<-ctx.Done()
}
