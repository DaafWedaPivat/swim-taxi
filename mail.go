package main

import (
	"fmt"
	"net/smtp"
	"os"
	"strings"
)

// sendMail delivers a simple plaintext email to the given recipients.
// If SMTP configuration is incomplete, it returns an error.
func sendMail(recipients []string, subject, body string) error {
	if len(recipients) == 0 {
		return nil
	}

	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	user := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASSWORD")
	from := os.Getenv("SMTP_FROM")
	if from == "" {
		from = user
	}

	if host == "" || port == "" || from == "" {
		return fmt.Errorf("SMTP Konfiguration unvollständig: host, port oder from fehlt")
	}

	var auth smtp.Auth
	if user != "" && pass != "" {
		auth = smtp.PlainAuth("", user, pass, host)
	}

	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", strings.Join(recipients, ",")),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
	}
	msg := []byte(strings.Join(headers, "\r\n") + body + "\r\n")

	addr := fmt.Sprintf("%s:%s", host, port)
	if err := smtp.SendMail(addr, auth, from, recipients, msg); err != nil {
		return fmt.Errorf("E-Mail-Versand fehlgeschlagen: %w", err)
	}
	return nil
}
