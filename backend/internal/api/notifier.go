package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/smtp"
	"strings"
)

type Notifier interface {
	Send(ctx context.Context, channel, recipient, subject, message string) (provider, ref string, err error)
	Live(channel string) bool
}

type SimulatedNotifier struct{}

func (SimulatedNotifier) Send(_ context.Context, channel, _, _, _ string) (string, string, error) {
	return "simulado:" + channel, "sim-ok", nil
}
func (SimulatedNotifier) Live(string) bool { return false }

type SMTPConfig struct {
	Host, Port, User, Password, From, FromName string
}

type GatewayNotifier struct {
	smtp *SMTPConfig
}

func NewGatewayNotifier(smtpCfg *SMTPConfig) *GatewayNotifier {
	return &GatewayNotifier{smtp: smtpCfg}
}

func (g *GatewayNotifier) Live(channel string) bool {
	return channel == "email" && g.smtp != nil && g.smtp.User != "" && g.smtp.Password != ""
}

func (g *GatewayNotifier) Send(_ context.Context, channel, recipient, subject, message string) (string, string, error) {
	if channel == "email" && g.Live("email") {
		if err := g.sendEmail(recipient, subject, message); err != nil {
			return "smtp", "", err
		}
		return "smtp", "sent", nil
	}
	slog.Info("notificación simulada", "channel", channel, "recipient", recipient, "subject", subject)
	return "simulado:" + channel, "sim-ok", nil
}

func (g *GatewayNotifier) sendEmail(to, subject, body string) error {
	from := g.smtp.From
	if from == "" {
		from = g.smtp.User
	}
	msg := strings.Join([]string{
		fmt.Sprintf("From: %s <%s>", g.smtp.FromName, from),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")
	auth := smtp.PlainAuth("", g.smtp.User, g.smtp.Password, g.smtp.Host)
	return smtp.SendMail(g.smtp.Host+":"+g.smtp.Port, auth, from, []string{to}, []byte(msg))
}
