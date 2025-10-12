package main

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/ian0113/go-ddd-example/internal/application"
	"github.com/ian0113/go-ddd-example/internal/domain/order"
	"github.com/ian0113/go-ddd-example/internal/domain/payment"
	"github.com/ian0113/go-ddd-example/internal/domain/refund"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/eventbus"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/persistence/postgres"
	"github.com/ian0113/go-ddd-example/internal/infrastructure/provider"
	"github.com/ian0113/go-ddd-example/internal/interface/rest"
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
	paymentProvider := provider.NewPaymentProvider()
	refundProvider := provider.NewRefundProvider()

	orderRepository := postgres.NewOrderRepository(psql)
	orderService := order.NewService(orderRepository, exchangeProvider)
	orderApp := application.NewOrderApp(ctx, rbmq, orderService)

	paymentRepository := postgres.NewPaymentRepository(psql)
	paymentService := payment.NewService(paymentRepository, paymentProvider)
	paymentApp := application.NewPaymentApp(ctx, rbmq, paymentService)

	refundRepository := postgres.NewRefundRepository(psql)
	refundService := refund.NewService(refundRepository, refundProvider)
	refundApp := application.NewRefundApp(ctx, rbmq, refundService)

	r := gin.Default()
	handler := rest.NewHandler(
		orderApp,
		paymentApp,
		refundApp,
	)
	rest.RegisterRoutes(r, handler)
	r.Run(":8080")
}
