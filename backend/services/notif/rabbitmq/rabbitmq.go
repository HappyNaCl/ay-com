package rabbitmq

import (
	"context"
	"encoding/json"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/thread"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/model"
	"github.com/HappyNaCl/tpa-web/backend/services/notif/types"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func SetupConsumer(db *gorm.DB, userClient users.UserServiceClient, 
	threadClient thread.ThreadServiceClient) error {
	// Use the same connection for all operations
	conn, err := amqp.Dial(os.Getenv("RABBITMQ_URL"))
	if err != nil {
		zap.L().Sugar().Errorf("Failed to connect to RabbitMQ: %v", err)
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		zap.L().Sugar().Errorf("Failed to open channel: %v", err)
		return err
	}

	queues := []string{
		"user_followed",
		"first_user_registration",
		"thread_liked",
		"thread_reposted",
		"thread_mentioned",
	}

	if err := setupQueuesAndConsumers(ch, queues, db, userClient, threadClient); err != nil {
		return err
	}

	go func() {
		closeChan := make(chan *amqp.Error)
		conn.NotifyClose(closeChan)
		err := <-closeChan
		zap.L().Sugar().Errorf("RabbitMQ connection closed: %v", err)
	}()

	return nil
}

func setupQueuesAndConsumers(ch *amqp.Channel, queues []string, db *gorm.DB,
	userClient users.UserServiceClient, threadClient thread.ThreadServiceClient) error {
	for _, q := range queues {
		if q == "first_user_registration" {
			exchangeName := "user_registration_exchange"
			
			if err := ch.ExchangeDeclare(
				exchangeName,
				"fanout",
				true, 
				false, 
				false, 
				false, 
				nil,
			); err != nil {
				zap.L().Sugar().Errorf("Failed to declare exchange: %v", err)
				continue
			}

			_, err := ch.QueueDeclare(
				q,
				true, 
				false,
				false, 
				false,
				nil,
			); 
			if err != nil {
				zap.L().Sugar().Errorf("Failed to declare queue: %v", err)
				continue
			}

			if err := ch.QueueBind(
				q,
				"", 
				exchangeName,
				false,
				nil,
			); err != nil {
				zap.L().Sugar().Errorf("Failed to bind queue: %v", err)
				continue
			}
		} else {
			if _, err := ch.QueueDeclare(
				q,
				true,
				false,
				false,
				false, 
				nil,
			); err != nil {
				zap.L().Sugar().Errorf("Failed to declare queue: %v", err)
				continue
			}
		}

		msgs, err := ch.Consume(
			q,
			"",
			false,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			zap.L().Sugar().Errorf("Failed to register consumer: %v", err)
			continue
		}

		go func(queueName string) {
			zap.L().Sugar().Infof("Started consuming messages from %s", queueName)
			for d := range msgs {
				handleQueueMessage(queueName, d, db, ch, userClient, threadClient)
				if err := d.Ack(false); err != nil {
					zap.L().Sugar().Errorf("Failed to acknowledge message: %v", err)
				}
			}
		}(q)
	}

	return nil
}


func handleQueueMessage(queueName string, d amqp.Delivery, db *gorm.DB, rabbitCh *amqp.Channel,
			userClient users.UserServiceClient, threadClient thread.ThreadServiceClient) {
	zap.L().Sugar().Infof("Received message from queue: %s", queueName)
	switch queueName {
	case "user_followed":
		// handleUserFollowed(d)
	case "first_user_registration":
		handleUserRegistration(d, db)
	case "thread_liked":
		handleThreadLiked(d, db, rabbitCh, userClient, threadClient)
	case "thread_reposted":
		handleThreadReposted(d, db, rabbitCh, userClient, threadClient)
	case "thread_mentioned":
		// handleThreadMentioned(d)
	default:
		zap.L().Sugar().Errorf("Unknown queue: %s", queueName)
	}
}

func handleUserRegistration(d amqp.Delivery, db *gorm.DB) {
	zap.L().Sugar().Infof("Received user registration message: %s", d.Body)
	var message struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(d.Body, &message); err != nil {
		zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
		return
	}
	
	pref := &model.UserPreference{
		Email: message.Email,
	}

	err := db.Create(pref).Error
	if err != nil {
		zap.L().Sugar().Errorf("Failed to create user preference: %s", err)
		return
	}
	zap.L().Sugar().Infof("User preference created: %s", message.Email)
}

func handleThreadLiked(d amqp.Delivery, db *gorm.DB, rabbitCh *amqp.Channel,
	userClient users.UserServiceClient, threadClient thread.ThreadServiceClient) {
	zap.L().Sugar().Infof("Received thread liked message: %s", d.Body)

	var message types.ThreadNotification
	if err := json.Unmarshal(d.Body, &message); err != nil {
		zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
		return
	}

	threadInfo, err := threadClient.GetThreadInfoById(context.Background(), &thread.GetThreadInfoByIdRequest{
		ThreadId: message.ThreadId,
	})
	if err != nil {
		zap.L().Sugar().Errorf("Failed to get thread info: %s", err)
		return
	}

	ActorInfo, err := userClient.GetUserInfo(context.Background(), &users.GetUserInfoRequest{
		Id: message.ActorId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get actor info: %s", err)
		return
	}
	
	recipientInfo, err := userClient.GetUserInfo(context.Background(), &users.GetUserInfoRequest{
		Id: threadInfo.UserId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get recipient info: %s", err)
		return
	}

	notification := &model.Notification{
		ActorId:      message.ActorId,
		RecipientId:  threadInfo.UserId,
		ThreadId:     &message.ThreadId,
		Type:		  message.Type,
	}

	err = db.Create(notification).Error
	if err != nil {
		zap.L().Sugar().Errorf("Failed to create notification: %s", err)
		return
	}

	var preference  model.UserPreference

	err = db.Select("like_notification").Where("email = ?", recipientInfo.Email).First(&preference).Error
	if err != nil {
		zap.L().Sugar().Infof("Failed to get user preference: %s", err)
		return
	}

	if preference.LikeNotification {
		mailMessage :=  &types.UserNotificationMessage{
			Email: recipientInfo.Email,
			Username: recipientInfo.Username,
			SenderName: ActorInfo.Name,
			Notification: "Like",
		}

		jsonData, err := json.Marshal(mailMessage)
		if err != nil {
			zap.L().Sugar().Errorf("Failed to marshal message: %s", err)
			return
		}

		rabbitCh.Publish(
			"",
			"user_notification",
			false,
			false,
			amqp.Publishing{
				ContentType: "application/json",
				Body: []byte(jsonData),
			},
		)
	}
	zap.L().Sugar().Infof("Notification created: %s", message.ThreadId)
}

func handleThreadReposted(d amqp.Delivery, db *gorm.DB, rabbitCh *amqp.Channel,
	userClient users.UserServiceClient, threadClient thread.ThreadServiceClient) {
	zap.L().Sugar().Infof("Received thread reposted message: %s", d.Body)

	var message types.ThreadNotification
	if err := json.Unmarshal(d.Body, &message); err != nil {
		zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
		return
	}

	threadInfo, err := threadClient.GetThreadInfoById(context.Background(), &thread.GetThreadInfoByIdRequest{
		ThreadId: message.ThreadId,
	})
	if err != nil {
		zap.L().Sugar().Errorf("Failed to get thread info: %s", err)
		return
	}

	ActorInfo, err := userClient.GetUserInfo(context.Background(), &users.GetUserInfoRequest{
		Id: message.ActorId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get actor info: %s", err)
		return
	}
	
	recipientInfo, err := userClient.GetUserInfo(context.Background(), &users.GetUserInfoRequest{
		Id: threadInfo.UserId,
	})

	if err != nil {
		zap.L().Sugar().Errorf("Failed to get recipient info: %s", err)
		return
	}

	notification := &model.Notification{
		ActorId:      message.ActorId,
		RecipientId:  threadInfo.UserId,
		ThreadId:     &message.ThreadId,
		Type:		  message.Type,
	}

	err = db.Create(notification).Error
	if err != nil {
		zap.L().Sugar().Errorf("Failed to create notification: %s", err)
		return
	}

	var preference  model.UserPreference

	err = db.Select("repost_notification").Where("email = ?", recipientInfo.Email).First(&preference).Error
	if err != nil {
		zap.L().Sugar().Errorf("Failed to get user preference: %s", err)
		return
	}

	if preference.RepostNotification {
		mailMessage :=  &types.UserNotificationMessage{
			Email: recipientInfo.Email,
			Username: recipientInfo.Username,
			SenderName: ActorInfo.Name,
			Notification: "Repost",
		}

		jsonData, err := json.Marshal(mailMessage)
		if err != nil {
			zap.L().Sugar().Errorf("Failed to marshal message: %s", err)
			return
		}

		rabbitCh.Publish(
			"",
			"user_notification",
			false,
			false,
			amqp.Publishing{
				ContentType: "application/json",
				Body: []byte(jsonData),
			},
		)
	}
	zap.L().Sugar().Infof("Notification created: %s", message.ThreadId)
}