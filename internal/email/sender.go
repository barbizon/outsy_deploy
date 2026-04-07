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
	from     string
	password string
}

func NewSender(host, port, from, password string) *Sender {
	return &Sender{host: host, port: port, from: from, password: password}
}

func (s *Sender) SendCode(ctx context.Context, to, code string) error {
	subject := "Your verification code"
	body := fmt.Sprintf("Your verification code is: %s\n\nThis code expires in 10 minutes.", code)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.from, to, subject, body)

	addr := net.JoinHostPort(s.host, s.port)
	auth := smtp.PlainAuth("", s.from, s.password, s.host)

	return smtp.SendMail(addr, auth, s.from, []string{to}, []byte(msg))
}
