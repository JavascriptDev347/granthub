package email

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	senderName  = "GrantHub"
	smtpTimeout = 15 * time.Second
)

type Config struct {
	Address  string // xat shu emaildan ketadi, login ham shu
	Password string
	Host     string
	Port     string
}

// send bitta HTML xatni yetkazadi. Har xato SMTP'ning qaysi
// qadamida to'xtaganini aytadi.
func (s *Sender) send(ctx context.Context, to, subject string, body []byte) error {
	message, err := buildMessage(s.config.Address, to, subject, body)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, smtpTimeout)
	defer cancel()

	client, err := s.connect(ctx)
	if err != nil {
		return err
	}
	defer client.Close()

	auth := smtp.PlainAuth("", s.config.Address, s.config.Password, s.config.Host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err := client.Mail(s.config.Address); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp rcpt to: %w", err)
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	if _, err := writer.Write(message); err != nil {
		return fmt.Errorf("smtp body: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("smtp finish: %w", err)
	}

	_ = client.Quit() // xat allaqachon qabul qilingan
	return nil
}

// connect faqat shifrlangan ulanish qaytaradi: 465-portda TLS darrov
// boshlanadi, 587-portda STARTTLS buyrug'i bilan yoqiladi.
func (s *Sender) connect(ctx context.Context) (*smtp.Client, error) {
	address := net.JoinHostPort(s.config.Host, s.config.Port)
	tlsConfig := &tls.Config{ServerName: s.config.Host, MinVersion: tls.VersionTLS12}

	var conn net.Conn
	var err error
	if s.config.Port == "465" {
		conn, err = (&tls.Dialer{Config: tlsConfig}).DialContext(ctx, "tcp", address)
	} else {
		conn, err = (&net.Dialer{}).DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return nil, fmt.Errorf("smtp dial: %w", err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(conn, s.config.Host)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("smtp greeting: %w", err)
	}

	if s.config.Port != "465" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			_ = client.Close()
			return nil, errors.New("smtp: server STARTTLS'ni qo'llamaydi")
		}
		if err := client.StartTLS(tlsConfig); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("smtp starttls: %w", err)
		}
	}

	return client, nil
}

func buildMessage(from, to, subject string, body []byte) ([]byte, error) {
	// Manzil ichidagi yangi qator qo'shimcha header bo'lib ketmasligi uchun.
	recipient, err := mail.ParseAddress(to)
	if err != nil {
		return nil, fmt.Errorf("email: qabul qiluvchi manzili noto'g'ri: %w", err)
	}

	sender := mail.Address{Name: senderName, Address: from}
	_, domain, _ := strings.Cut(from, "@")

	var message bytes.Buffer
	fmt.Fprintf(&message, "From: %s\r\n", sender.String())
	fmt.Fprintf(&message, "To: %s\r\n", recipient.String())
	fmt.Fprintf(&message, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", subject))
	fmt.Fprintf(&message, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&message, "Message-ID: <%s@%s>\r\n", uuid.NewString(), domain)
	message.WriteString("MIME-Version: 1.0\r\n")
	message.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	message.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")

	writer := quotedprintable.NewWriter(&message)
	if _, err := writer.Write(body); err != nil {
		return nil, fmt.Errorf("email: body: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("email: body: %w", err)
	}

	return message.Bytes(), nil
}
