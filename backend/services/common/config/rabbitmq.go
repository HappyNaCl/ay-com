package config

import (
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

func ConnectPublisher(queueName string, local bool) (*amqp.Connection, *amqp.Channel, error) {
	var url string

	if local {
		url = os.Getenv("LOCAL_RABBITMQ_URL")
	} else{
		url = os.Getenv("RABBITMQ_URL")
	}


	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, nil,  err
	}

	zap.L().Sugar().Infof("Connected to RabbitMQ: %s", url)

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, nil,  err
	}

	_, err = ch.QueueDeclare(
		queueName,
		true, 
		false, 
		false, 
		false, 
		nil,   
	)

	if err != nil {
		ch.Close()
		conn.Close()
		zap.L().Sugar().Errorf("Failed to declare queue %s: %s", queueName, err)
		return nil, nil, err
	}

	return conn, ch, nil
}