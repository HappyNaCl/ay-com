package rabbitmq

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/HappyNaCl/tpa-web/backend/services/mail/config"
	"github.com/HappyNaCl/tpa-web/backend/services/mail/types"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
	"gopkg.in/gomail.v2"
)

var dialer *gomail.Dialer

func SetupConsumer() error{
	var err error
	dialer, err = config.SetupDialer()
	if err != nil {
		return err
	}

	conn, err := amqp.Dial(os.Getenv("RABBITMQ_URL"))

	if err != nil {
		panic(err)
	}

	defer conn.Close()

	ch, err := conn.Channel()
	
	if err != nil {
		panic(err)
	}

	defer ch.Close()

	queue := []string{
		"user_verification",
		"user_registration",
		"user_notification",
		"user_reports",
		"user_newsletter",
	}

	consumeQueue(ch, queue)
	return nil
}

func consumeQueue(ch *amqp.Channel, queues []string) {
	for _, q := range queues {
		if q == "user_registration" {
			exchangeName := "user_registration_exchange"
			err := ch.ExchangeDeclare(
				exchangeName,
				"fanout",
				true,
				false,
				false,
				false,
				nil,
			)
			if err != nil {
				zap.L().Sugar().Errorf("Failed to declare fanout exchange: %s", err)
				continue
			}

			_, err = ch.QueueDeclare(
				q,
				true,
				false, 
				false, 
				false, 
				nil,
			)
			if err != nil {
				zap.L().Sugar().Errorf("Failed to declare fanout queue: %s", err)
				continue
			}

			err = ch.QueueBind(
				q,
				"",
				exchangeName,
				false,
				nil,
			)
			if err != nil {
				zap.L().Sugar().Errorf("Failed to bind fanout queue: %s", err)
				continue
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
				zap.L().Sugar().Errorf("Failed to register consumer for fanout queue: %s", err)
				continue
			}

			go func(queueName string, deliveries <-chan amqp.Delivery) {
				zap.L().Sugar().Infof(" [*] Waiting for fanout messages in %s", queueName)
				for d := range deliveries {
					handleQueueMessage(q, d)
					d.Ack(false)
				}
			}(q, msgs)

		} else {
			_, err := ch.QueueDeclare(
				q,
				true,
				false,
				false,
				false,
				nil,
			)
			if err != nil {
				zap.L().Sugar().Errorf("Failed to declare queue %s: %s", q, err)
				continue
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
				zap.L().Sugar().Errorf("Failed to register a consumer for queue %s: %s", q, err)
				continue
			}

			go func(queueName string, deliveries <-chan amqp.Delivery) {
				zap.L().Sugar().Infof(" [*] Waiting for messages in %s", queueName)
				for d := range deliveries {
					handleQueueMessage(queueName, d)
					d.Ack(false)
				}
			}(q, msgs)
		}
	}

	select {}
}

func handleQueueMessage(q string, d amqp.Delivery) {
	m := gomail.NewMessage()
	
	switch q {
	case "user_verification":{
		var message types.UserVerificationMessage
		if err := json.Unmarshal(d.Body, &message); err != nil {
			zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
			return
		}

		m.SetHeader("From", os.Getenv("SMTP_EMAIL"))
		m.SetHeader("To", message.Email)
		m.SetHeader("Subject", "AY.com Email Verification")
		htmlBody := fmt.Sprintf(`
					<div style="font-family: Arial, sans-serif; line-height: 1.6;">
						<h1 style="color: #333;">AY.com Notification</h1>
						<p>Hello,</p>
						<p>We received a request to verify your email: <strong>%s</strong>.</p>
						<p>Your One-Time Password (OTP) is:</p>
						<h2 style="color: #007BFF;">%s</h2>
						<p>Please enter this code to continue. This code will expire in a few minutes.</p>
						<p>Thank you!</p>
					</div>
					`, message.Email, message.OTP)
		m.SetBody("text/html", htmlBody)
		if err := dialer.DialAndSend(m); err != nil {
			zap.L().Sugar().Errorf("Failed to send email: %s", err)
			return
		}
		zap.L().Sugar().Infof("Email sent to %s", message.Email)
	}

	case "user_registration":{
		var message types.UserRegistrationMessage
		if err := json.Unmarshal(d.Body, &message); err != nil {
			zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
			return
		}
		m.SetHeader("From", os.Getenv("SMTP_EMAIL"))
		m.SetHeader("To", message.Email)
		m.SetHeader("Subject", "AY.com Registration Successfully")
		htmlBody := fmt.Sprintf(`
		<div style="font-family: Arial, sans-serif; line-height: 1.6;">
			<h1 style="color: #333;">Welcome to AY.com!</h1>
			<p>Dear <strong>%s</strong>,</p>
			<p>Thank you for registering with AY.com. We're excited to have you on board!</p>
			<p>Your registered email is: <strong>%s</strong>.</p>
			<p>We hope you enjoy your experience with us. If you have any questions, feel free to reach out.</p>
			<p>Best regards,<br>AY.com Team</p>
		</div>
	`, message.Username, message.Email)
		m.SetBody("text/html", htmlBody)
		if err := dialer.DialAndSend(m); err != nil {
			zap.L().Sugar().Errorf("Failed to send email: %s", err)
			return
		}
		zap.L().Sugar().Infof("Email sent to %s", message.Email)
	}

	case "user_notification":{
		var message types.UserNotificationMessage
		if err := json.Unmarshal(d.Body, &message); err != nil {
			zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
			return
		}
		m.SetHeader("From", os.Getenv("SMTP_EMAIL"))
		m.SetHeader("To", message.Email)
		m.SetHeader("Subject", "AY.com Notification")
		htmlBody := buildUserNotificationEmail(message)
		m.SetBody("text/html", htmlBody)
		if err := dialer.DialAndSend(m); err != nil {
			zap.L().Sugar().Errorf("Failed to send email: %s", err)
			return
		}
		zap.L().Sugar().Infof("Email sent to %s", message.Email)
	}

	case "user_reports":{
		var message types.UserReportMessage
		if err := json.Unmarshal(d.Body, &message); err != nil {
			zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
			return
		}
		m.SetHeader("From", os.Getenv("SMTP_EMAIL"))
		m.SetHeader("To", message.Email)
		m.SetHeader("Subject", "AY.com Report")
		htmlBody := fmt.Sprintf(`
						<div style="max-width: 600px; margin: auto; background: white; padding: 20px; border-radius: 10px; box-shadow: 0 2px 5px rgba(0,0,0,0.1);">
							<h1 style="color: #333;">Report Submission Confirmation</h1>
							<p>Hello <strong>%s</strong>,</p>
							<p>Thank you for submitting a report. Here are the details of the report you filed:</p>
							
							<table style="width: 100%%; border-collapse: collapse; margin-top: 20px;">
								<tr>
									<td style="padding: 8px; border: 1px solid #ddd; background-color: #f9f9f9;"><strong>Report ID</strong></td>
									<td style="padding: 8px; border: 1px solid #ddd;">%s</td>
								</tr>
								<tr>
									<td style="padding: 8px; border: 1px solid #ddd; background-color: #f9f9f9;"><strong>Reported Name</strong></td>
									<td style="padding: 8px; border: 1px solid #ddd;">%s</td>
								</tr>
								<tr>
									<td style="padding: 8px; border: 1px solid #ddd; background-color: #f9f9f9;"><strong>Reason</strong></td>
									<td style="padding: 8px; border: 1px solid #ddd;">%s</td>
								</tr>
							</table>

							<p style="margin-top: 30px;">We will review the report and take appropriate action. You will be notified once the investigation is complete.</p>
							<p>If you have any further questions, feel free to reach out to our support team.</p>
							
							<p style="color: #888;">This is an automated notification from AY.com</p>
						</div>
				`, message.Username, message.ReportID, message.ReportedName, message.ReportedReason)
		m.SetBody("text/html", htmlBody)
		if err := dialer.DialAndSend(m); err != nil {
			zap.L().Sugar().Errorf("Failed to send email: %s", err)
			return
		}
		zap.L().Sugar().Infof("Email sent to %s", message.Email)
	}

	case "user_newsletter":{
		var message types.UserNewsletterMessage
		if err := json.Unmarshal(d.Body, &message); err != nil {
			zap.L().Sugar().Errorf("Failed to unmarshal message: %s", err)
			return
		}

		m.SetHeader("From", os.Getenv("SMTP_EMAIL"))
		m.SetHeader("Subject", "AY.com Report")
		
		htmlBody := `
<div style="max-width: 600px; margin: auto; background: white; padding: 30px; border-radius: 10px; box-shadow: 0 4px 10px rgba(0,0,0,0.1); font-family: Arial, sans-serif;">
  <h1 style="color: #2c3e50;">AY Newsletter</h1>

  <p style="font-size: 16px; color: #333;">%s</p>

  <hr style="margin: 40px 0; border: none; border-top: 1px solid #eee;" />

  <p style="font-size: 14px; color: #888;">You're receiving this email because you subscribed to AY.com updates.</p>
  <p style="font-size: 14px; color: #aaa;">© 2025 AY.com. All rights reserved.</p>
</div>
`
		for _, email := range message.Email {
			m.SetHeader("To", email)
			formattedBody := fmt.Sprintf(htmlBody, message.Message)
			m.SetBody("text/html", formattedBody)
			if err := dialer.DialAndSend(m); err != nil {
				zap.L().Sugar().Errorf("Failed to send email: %s", err)
				return
			}
			zap.L().Sugar().Infof("Newsletter email sent to %s", email)
		}
		
	}
}

}


func buildUserNotificationEmail(message types.UserNotificationMessage) string {
	var notificationContent string

	switch message.Notification {
	case "Like":
		notificationContent = fmt.Sprintf(`<p><strong>%s</strong> liked your post!</p>`, message.SenderName)
	case "Repost":
		notificationContent = fmt.Sprintf(`<p><strong>%s</strong> reposted your content!</p>`, message.SenderName)
	case "Follow":
		notificationContent = fmt.Sprintf(`<p><strong>%s</strong> started following you!</p>`, message.SenderName)
	case "Mentions":
		notificationContent = fmt.Sprintf(`<p><strong>%s</strong> mentioned you in a post!</p>`, message.SenderName)
	case "Community":
		notificationContent = fmt.Sprintf(`<p><strong>%s</strong> invited you to join a community!</p>`, message.SenderName)
	default:
		notificationContent = fmt.Sprintf(`<p>You have a new notification from <strong>%s</strong>.</p>`, message.SenderName)
	}

	return fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<meta charset="UTF-8">
			<title>New Notification - AY.com</title>
		</head>
		<body style="font-family: Arial, sans-serif; background-color: #f9f9f9; padding: 20px;">
			<div style="max-width: 600px; margin: auto; background: white; padding: 20px; border-radius: 10px; box-shadow: 0 2px 5px rgba(0,0,0,0.1);">
				<h2 style="color: #333;">Hello, %s!</h2>
				%s
				<p style="margin-top: 30px;">Log in now to check it out!</p>
				<p style="color: #888;">This is an automated notification from AY.com</p>
			</div>
		</body>
		</html>
	`, message.Username, notificationContent)
}
