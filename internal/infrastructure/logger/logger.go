package logger

import (
	"time"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"github.com/sirupsen/logrus"
)

// VlFormatter — JSON-форматтер с переводом времени в часовой пояс из конфига.
type VlFormatter struct {
	logrus.Formatter
	loc *time.Location
}

// Format — переопределение времени записи в локальный часовой пояс.
func (vl VlFormatter) Format(e *logrus.Entry) ([]byte, error) {
	e.Time = e.Time.In(vl.loc)
	return vl.Formatter.Format(e)
}

// NewLogger — логгер сервиса (уровень и часовой пояс — из конфига).
func NewLogger(cfg *dto.Config) (*logrus.Logger, error) {
	loc, err := time.LoadLocation(cfg.TimeZone)
	if err != nil {
		loc = time.Local
	}

	logger := logrus.New()
	logger.SetLevel(cfg.LogLevel)
	logger.SetFormatter(VlFormatter{Formatter: &logrus.JSONFormatter{}, loc: loc})

	return logger, nil
}
