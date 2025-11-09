package email

import (
	"context"
	"log"
	"time"
)

type LoggerSender struct {
	logger *log.Logger
}

func NewLoggerSender(l *log.Logger) *LoggerSender {
	if l == nil {
		l = log.Default()
	}
	return &LoggerSender{logger: l}
}

func (s *LoggerSender) SendMagicLink(ctx context.Context, email, token string, expiresAt time.Time) error {
	s.logger.Printf("magic link requested: email=%s token=%s expires_at=%s trace_id=%v", email, token, expiresAt.Format(time.RFC3339), ctx.Value("trace_id"))
	return nil
}
