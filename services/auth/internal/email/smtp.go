package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type SMTPSender struct {
	host     string
	port     int
	username string
	password string
	from     string
	loginURL string
}

func NewSMTPSender(host string, port int, username, password, from, loginURL string) (*SMTPSender, error) {
	if host == "" {
		return nil, fmt.Errorf("smtp host required")
	}
	return &SMTPSender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
		loginURL: loginURL,
	}, nil
}

func (s *SMTPSender) SendMagicLink(ctx context.Context, email, token string, expiresAt time.Time) error {
	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	link := fmt.Sprintf("%s?token=%s", s.loginURL, token)
	body := fmt.Sprintf("Subject: Your Mari Wallet login link\r\nFrom: %s\r\nTo: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nUse the link below to complete your login (expires at %s UTC):\r\n\r\n%s\r\n", s.from, email, expiresAt.UTC().Format(time.RFC1123), link)

	var auth smtp.Auth
	if s.username != "" {
		auth = smtp.PlainAuth("", s.username, s.password, s.host)
	}

	d := net.Dialer{}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("smtp client: %w", err)
	}
	defer client.Quit()

	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsConfig := &tls.Config{
			ServerName:         s.host,
			InsecureSkipVerify: strings.HasSuffix(s.host, "localhost") || strings.HasSuffix(s.host, ".local"),
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}

	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	if err := client.Mail(s.from); err != nil {
		return fmt.Errorf("smtp mail: %w", err)
	}
	if err := client.Rcpt(email); err != nil {
		return fmt.Errorf("smtp rcpt: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := writer.Write([]byte(body)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("smtp write: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("smtp close: %w", err)
	}

	return nil
}
