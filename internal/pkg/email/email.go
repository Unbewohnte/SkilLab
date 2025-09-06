package email

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"

	"gopkg.in/gomail.v2"
)

// Service handles email operations
type Service struct {
	config Config
	dialer *gomail.Dialer
}

// New creates a new email service
func New(config Config) *Service {
	dialer := gomail.NewDialer(config.SMTPHost, config.SMTPPort, config.SMTPUser, config.SMTPPassword)
	dialer.TLSConfig = &tls.Config{InsecureSkipVerify: false, ServerName: config.SMTPHost}

	return &Service{
		config: config,
		dialer: dialer,
	}
}

// Send sends an email
func (s *Service) Send(email Email) error {
	log.Printf("Attempting to send email to: %s", email.To)
	log.Printf("Email subject: %s", email.Subject)

	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("%s <%s>", s.config.FromName, s.config.FromAddress))
	m.SetHeader("To", email.To)
	m.SetHeader("Subject", email.Subject)

	if email.HTMLBody != "" {
		m.SetBody("text/html", email.HTMLBody)
		if email.Body != "" {
			m.AddAlternative("text/plain", email.Body)
		}
	} else {
		m.SetBody("text/plain", email.Body)
	}

	log.Printf("Connecting to SMTP server: %s:%d", s.config.SMTPHost, s.config.SMTPPort)

	// Send the email
	if err := s.dialer.DialAndSend(m); err != nil {
		log.Printf("Failed to send email: %v", err)
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("Email sent successfully to: %s", email.To)
	return nil
}

// SendTemplate sends an email using a predefined template
func (s *Service) SendTemplate(to string, emailType EmailType, data map[string]interface{}) error {
	template, err := getTemplate(emailType, data)
	if err != nil {
		return err
	}

	email := Email{
		To:       to,
		Subject:  template.Subject,
		Body:     template.TextBody,
		HTMLBody: template.HTMLBody,
	}

	return s.Send(email)
}

// TestConnection tests the SMTP connection
func (s *Service) TestConnection() error {
	auth := smtp.PlainAuth("", s.config.SMTPUser, s.config.SMTPPassword, s.config.SMTPHost)

	conn, err := tls.Dial("tcp", fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort), &tls.Config{
		ServerName: s.config.SMTPHost,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.config.SMTPHost)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer client.Close()

	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP authentication failed: %w", err)
	}

	return nil
}

// SimpleSend is a simplified function for sending emails without creating a service
func SimpleSend(config Config, to, subject, body string) error {
	service := New(config)
	email := Email{
		To:      to,
		Subject: subject,
		Body:    body,
	}
	return service.Send(email)
}
