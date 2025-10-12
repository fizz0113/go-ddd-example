package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Config struct {
	Host     string
	Username string
	Password string
	VHost    string
}

type RabbitMQ struct {
	ctx     context.Context
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQ(ctx context.Context, cfg *Config) *RabbitMQ {
	url := fmt.Sprintf("amqp://%s:%s@%s/%s",
		cfg.Username,
		cfg.Password,
		cfg.Host,
		cfg.VHost,
	)
	conn, err := amqp.Dial(url)
	if err != nil {
		panic(err)
	}
	ch, err := conn.Channel()
	if err != nil {
		panic(err)
	}
	return &RabbitMQ{ctx: ctx, conn: conn, channel: ch}
}

func (r *RabbitMQ) Close() {
	r.channel.Close()
	r.conn.Close()
}

type RabbitMQDirectExchange struct {
	*RabbitMQ
	exchangeName string
}

func NewRabbitMQDirectExchange(ctx context.Context, cfg *Config, exchangeName string) *RabbitMQDirectExchange {
	rabbitMQ := NewRabbitMQ(ctx, cfg)
	err := rabbitMQ.channel.ExchangeDeclare(
		exchangeName,
		"direct",   // kind
		true,       // durable
		false,      // auto delete
		false,      // internal
		false,      // no waite
		amqp.Table{ // args
			// "alternate-exchange": "",
		},
	)
	if err != nil {
		panic(err)
	}
	return &RabbitMQDirectExchange{
		RabbitMQ:     rabbitMQ,
		exchangeName: exchangeName,
	}
}

func (r *RabbitMQDirectExchange) DeclareQueue(queueName string) error {
	eqName := fmt.Sprintf("%s.%s", r.exchangeName, queueName)
	_, err := r.channel.QueueDeclare(
		eqName,     // name
		true,       // durable
		false,      // delete when unused
		false,      // exclusive
		false,      // no-wait
		amqp.Table{ // arguments
			// "x-expires":                 10000, // Number: ms
			// "x-message-ttl":             10,    // Number:
			// "x-overflow":                "",    // String
			// "x-single-active-consumer":  false, // Boolean
			// "x-dead-letter-exchange":    "",    // String
			// "x-dead-letter-routing-key": "",    // String
			// "x-max-length":              10,    // Number
			// "x-max-length-bytes":        10,    // Number
			// "x-max-priority":            10,    // Number
			// "x-queue-version":           10,    // Number
			// "x-queue-master-locator":    "",    // String
		},
	)
	if err != nil {
		return err
	}
	err = r.channel.QueueBind(
		eqName,         // queue name
		queueName,      // route key
		r.exchangeName, // bind exchange
		false,          // no wait
		nil,            // args
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *RabbitMQDirectExchange) Publish(queueName string, m map[string]interface{}) error {
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return r.channel.Publish(
		r.exchangeName, // exchange
		queueName,      // routing key = queue name
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (r *RabbitMQDirectExchange) Subscribe(queueName string, handler func(m map[string]interface{}) error) error {
	eqName := fmt.Sprintf("%s.%s", r.exchangeName, queueName)
	msgs, err := r.channel.Consume(
		eqName,
		"",
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		return err
	}
	go func() {
		for {
			select {
			case <-r.ctx.Done():
				return
			case msg := <-msgs:
				m := make(map[string]interface{}, 0)
				err = json.Unmarshal(msg.Body, &m)
				if err != nil {
					log.Println("rabbitmq subscribe handler err:", err)
					continue
				}
				handler(m)
			}
		}
	}()
	return nil
}
