package middleware

import (
	"net"
	"net/http"
	"strings"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"github.com/sirupsen/logrus"
)

const (
	ipNotFound = "ip not found"
	headerXFF  = "X-Forwarded-For"
	headerXRI  = "X-Real-IP"
)

// MiddleWare — набор middleware'ов сервиса.
type MiddleWare struct {
	log          *logrus.Logger
	corsSettings *dto.CorsSettings
}

// NewMiddleWare — конструктор.
func NewMiddleWare(
	log *logrus.Logger,
	corsSettings *dto.CorsSettings,
) *MiddleWare {
	return &MiddleWare{
		log:          log,
		corsSettings: corsSettings,
	}
}

// getIP — ip клиента из хедеров X-Real-IP / X-Forwarded-For или RemoteAddr.
func (mw *MiddleWare) getIP(r *http.Request) string {
	ip := r.Header.Get(headerXRI)
	if net.ParseIP(ip) != nil {
		return ip
	}

	ips := r.Header.Get(headerXFF)
	ipsArr := strings.Split(ips, ",")
	for _, ip := range ipsArr {
		if net.ParseIP(ip) != nil {
			return ip
		}
	}

	ip, _, _ = net.SplitHostPort(r.RemoteAddr)
	if net.ParseIP(ip) != nil {
		return ip
	}

	return ipNotFound
}
