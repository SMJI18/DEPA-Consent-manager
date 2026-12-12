package services

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"depa-consent-backend/models"
	"github.com/google/uuid"
)

func AccountMailKey() string {
	if key := os.Getenv("MAIL_TOKEN_SECRET"); key != "" {
		return key
	}
	return os.Getenv("JWT_SECRET")
}

func ValidateAccountMail() error {
	port, err := strconv.Atoi(os.Getenv("SMTP_PORT"))
	_, addressErr := mail.ParseAddress(os.Getenv("SMTP_FROM"))
	if err != nil || port < 1 || port > 65535 || addressErr != nil || os.Getenv("SMTP_HOST") == "" {
		return errors.New("SMTP_HOST, SMTP_PORT and SMTP_FROM must be configured")
	}
	if (os.Getenv("SMTP_USERNAME") == "") != (os.Getenv("SMTP_PASSWORD") == "") {
		return errors.New("SMTP_USERNAME and SMTP_PASSWORD must be set together")
	}
	return nil
}

func DeliverAccountMail(email, kind, code string) error {
	subject, label, minutes := "Verify your DEPA email", "Verification code", 30
	if kind == models.PasswordRecovery {
		subject, label, minutes = "Reset your DEPA password", "Password reset code", 20
	}
	if os.Getenv("APP_ENV") == "development" && os.Getenv("DEV_EMAIL_DIR") != "" {
		directory := os.Getenv("DEV_EMAIL_DIR")
		if err := os.MkdirAll(directory, 0700); err != nil {
			return err
		}
		if info, err := os.Stat(directory); err != nil || info.Mode().Perm()&0077 != 0 {
			return errors.New("development mail directory must be private")
		}
		return os.WriteFile(filepath.Join(directory, uuid.NewString()+".txt"),
			[]byte(fmt.Sprintf("To: %s\n%s: %s\n", email, label, code)), 0600)
	}
	body := fmt.Sprintf("%s: %s\r\nIt expires in %d minutes.\r\n", label, code, minutes)
	return deliverSMTP(email, subject, body)
}

func deliverSMTP(email, subject, body string) error {
	if strings.ContainsAny(subject, "\r\n") {
		return errors.New("invalid mail subject")
	}
	host, port, from := os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"), os.Getenv("SMTP_FROM")
	if host == "" || port == "" || from == "" {
		return errors.New("mail delivery is unavailable")
	}
	sender, err := mail.ParseAddress(from)
	if err != nil {
		return err
	}
	recipient, err := mail.ParseAddress(email)
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err = conn.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if username := os.Getenv("SMTP_USERNAME"); username != "" {
		if err := client.Auth(smtp.PlainAuth("", username, os.Getenv("SMTP_PASSWORD"), host)); err != nil {
			return err
		}
	}
	if err := client.Mail(sender.Address); err != nil {
		return err
	}
	if err := client.Rcpt(recipient.Address); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(writer, "From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s", sender, recipient, subject, body)
	if err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	_ = client.Quit()
	return nil
}
