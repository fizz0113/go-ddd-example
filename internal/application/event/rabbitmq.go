package event

type RabbitmqProducer interface {
	Publish(queueName string, m map[string]interface{}) error
}

type RabbitmqConsumer interface {
	Subscribe(queueName string, handler func(m map[string]interface{}) error) error
}

type RabbitmqPublisher interface {
	Publish(queueName string, m map[string]interface{}) error
}

type RabbitmqSubscriber interface {
	Subscribe(queueName string, handler func(m map[string]interface{}) error) error
}
