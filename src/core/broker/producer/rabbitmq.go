package producer

import "github.com/faujiahmat/zentra-auth-service/src/interface/delivery"

type RabbitMQ struct {
	Email delivery.EmailBroker
}

func NewRabbitMQ(email delivery.EmailBroker) *RabbitMQ {
	return &RabbitMQ{
		Email: email,
	}
}
