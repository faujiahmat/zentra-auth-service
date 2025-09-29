package util

import (
	"github.com/faujiahmat/zentra-auth-service/src/core/broker/producer"
	"github.com/faujiahmat/zentra-auth-service/src/mock/delivery"
)

func InitRabbitMQ() (*producer.RabbitMQ, *delivery.EmailBrokerMock) {
	emailBrokerDelivery := delivery.NewEmailBrokerMock()
	rabbitMQClient := producer.NewRabbitMQ(emailBrokerDelivery)

	return rabbitMQClient, emailBrokerDelivery
}
