package app

import (
	"context"
	"log"

	"github.com/google/uuid"
)

type LoggerProvider struct {
	logger *log.Logger
}

func NewLoggerProvider(logger *log.Logger) *LoggerProvider {
	if logger == nil {
		logger = log.Default()
	}
	return &LoggerProvider{logger: logger}
}

func (p *LoggerProvider) SendEmail(ctx context.Context, to, subject, body string) (string, error) {
	id := uuid.NewString()
	p.logger.Printf("notification email: id=%s to=%s subject=%s len=%d", id, to, subject, len(body))
	return id, nil
}

func (p *LoggerProvider) SendPush(ctx context.Context, deviceToken, title, body string, metadata map[string]string) (string, error) {
	id := uuid.NewString()
	p.logger.Printf("notification push: id=%s device=%s title=%s len=%d metadata=%v", id, deviceToken, title, len(body), metadata)
	return id, nil
}
