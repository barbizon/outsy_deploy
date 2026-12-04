package email

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
)

type Sender struct {
	host     string
	port     string
	user     string
	from     string
	password string
}

// NewSender builds an SMTP sender. user is the SMTP login; when empty the from address is used
// (Gmail), while services like Resend or SES need their own username.
func NewSender(host, port, user, from, password string) *Sender {
	if user == "" {
		user = from
	}
	return &Sender{host: host, port: port, user: user, from: from, password: password}
}

func (s *Sender) SendCode(ctx context.Context, to, code string) error {
	subject := "Your verification code"
	body := fmt.Sprintf("Your verification code is: %s\n\nThis code expires in 10 minutes.", code)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.from, to, subject, body)

	addr := net.JoinHostPort(s.host, s.port)
	auth := smtp.PlainAuth("", s.user, s.password, s.host)

	return smtp.SendMail(addr, auth, s.from, []string{to}, []byte(msg))
}
