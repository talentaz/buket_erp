package middleware

import (
	"github.com/julienschmidt/httprouter"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
)

type funcMiddleware func(next httprouter.Handle) httprouter.Handle

type Middleware struct {
	middleware []funcMiddleware
}

func New(cfg *config.Config) *Middleware {
	m := make([]funcMiddleware, 0)
	auth := NewAuth(cfg)
	logReqMW := newLogMW()
	m = append(m, logReqMW.LogReq, auth.Auth)

	return &Middleware{middleware: m}
}

func (m *Middleware) Use(next httprouter.Handle) httprouter.Handle {
	if len(m.middleware) < 1 {
		return next
	}

	wrapped := next

	for i := len(m.middleware) - 1; i >= 0; i-- {
		wrapped = m.middleware[i](wrapped)
	}

	return wrapped
}
