package services

import (
	"fmt"
	"net/smtp"
)

type EmailService struct {
	smtpHost string
	smtpPort string
	username string
	password string
}

func NewEmailService(host, port, user, pass string) *EmailService {
	return &EmailService{host, port, user, pass}
}

func (s *EmailService) SendOTP(to string, code string) error {
	auth := smtp.PlainAuth("", s.username, s.password, s.smtpHost)

	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: Tu codigo de verificacion\r\n"+
		"\r\n"+
		"Tu codigo es: %s\r\n", to, code))

	// Envío real
	addr := s.smtpHost + ":" + s.smtpPort
	return smtp.SendMail(addr, auth, s.username, []string{to}, msg)
}
