package middleware

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	log "github.com/sirupsen/logrus"
)

type logReqMW struct {
}

func newLogMW() *logReqMW {
	return &logReqMW{}
}

func (l *logReqMW) LogReq(next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
		log.Infof("REQ: %s", r.URL.String())
		next(w, r, params)
	}
}
