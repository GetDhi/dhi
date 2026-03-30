package mail

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"net/smtp"
	"strings"
	texttmpl "text/template"

	"dhi/internal/config"
)

type Message struct {
	ToEmail  string
	ToName   string
	Subject  string
	HTMLBody string
	TextBody string
}

type Service struct {
	cfg    config.EmailConfig
	logger *slog.Logger
}

func NewService(cfg config.EmailConfig, logger *slog.Logger) *Service {
	return &Service{cfg: cfg, logger: logger}
}

func (s *Service) Send(ctx context.Context, message Message) error {
	_ = ctx
	if strings.TrimSpace(message.ToEmail) == "" {
		return fmt.Errorf("recipient email is required")
	}
	if strings.TrimSpace(message.Subject) == "" {
		return fmt.Errorf("message subject is required")
	}

	if !s.cfg.Enabled {
		s.logger.Info("email delivery disabled; logging message instead",
			"to", message.ToEmail,
			"subject", message.Subject,
		)
		return nil
	}

	fromHeader := s.cfg.FromEmail
	if strings.TrimSpace(s.cfg.FromName) != "" {
		fromHeader = fmt.Sprintf("%s <%s>", s.cfg.FromName, s.cfg.FromEmail)
	}

	body := message.TextBody
	contentType := "text/plain; charset=UTF-8"
	if strings.TrimSpace(message.HTMLBody) != "" {
		body = message.HTMLBody
		contentType = "text/html; charset=UTF-8"
	}

	payload := strings.Join([]string{
		"From: " + fromHeader,
		"To: " + message.ToEmail,
		"Subject: " + message.Subject,
		"MIME-Version: 1.0",
		"Content-Type: " + contentType,
		"",
		body,
	}, "\r\n")

	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)
	var auth smtp.Auth
	if strings.TrimSpace(s.cfg.SMTPUser) != "" {
		auth = smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPass, s.cfg.SMTPHost)
	}
	if err := smtp.SendMail(addr, auth, s.cfg.FromEmail, []string{message.ToEmail}, []byte(payload)); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}
	return nil
}

func RenderHTML(name, source string, data any) (string, error) {
	tmpl, err := template.New(name).Parse(source)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return "", err
	}
	return out.String(), nil
}

func RenderText(name, source string, data any) (string, error) {
	tmpl, err := texttmpl.New(name).Parse(source)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return "", err
	}
	return out.String(), nil
}
