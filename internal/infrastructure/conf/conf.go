package conf

import (
	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"github.com/kelseyhightower/envconfig"
)

const (
	cfgPrefix = "book-service"
)

// NewConf — конфигурация сервиса из переменных окружения (BOOK_SERVICE_*).
func NewConf() (*dto.Config, error) {
	cfg := &dto.Config{}

	err := envconfig.Process(cfgPrefix, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
