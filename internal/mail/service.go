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
	ToEmail   string
	ToName    string
	Subject   string
	HTMLBody  string
	TextBody  string
	FromName  string
	FromEmail string
	ReplyTo   string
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

	fromEmail := strings.TrimSpace(s.cfg.FromEmail)
	if strings.TrimSpace(message.FromEmail) != "" {
		fromEmail = strings.TrimSpace(message.FromEmail)
	}
	fromName := strings.TrimSpace(s.cfg.FromName)
	if strings.TrimSpace(message.FromName) != "" {
		fromName = strings.TrimSpace(message.FromName)
	}
	fromHeader := fromEmail
	if fromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", fromName, fromEmail)
	}

	body := message.TextBody
	contentType := "text/plain; charset=UTF-8"
	if strings.TrimSpace(message.HTMLBody) != "" {
		body = message.HTMLBody
		contentType = "text/html; charset=UTF-8"
	}

	headers := []string{
		"From: " + fromHeader,
		"To: " + message.ToEmail,
		"Subject: " + message.Subject,
		"MIME-Version: 1.0",
		"Content-Type: " + contentType,
	}
	if strings.TrimSpace(message.ReplyTo) != "" {
		headers = append(headers, "Reply-To: "+strings.TrimSpace(message.ReplyTo))
	}
	payload := strings.Join(append(headers, "", body), "\r\n")

	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)
	var auth smtp.Auth
	if strings.TrimSpace(s.cfg.SMTPUser) != "" {
		auth = smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPass, s.cfg.SMTPHost)
	}
	if err := smtp.SendMail(addr, auth, fromEmail, []string{message.ToEmail}, []byte(payload)); err != nil {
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

// Enabled reports whether delivery is configured, so account flows do not claim an email was sent when it was only logged.
func (s *Service) Enabled() bool { return s.cfg.Enabled }
