package app

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	httpSwagger "github.com/swaggo/http-swagger"
)

func (m *Manager) Swagger() httprouter.Handle {
	return func(writer http.ResponseWriter, request *http.Request, params httprouter.Params) {
		writer.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)

		username, password, authOK := request.BasicAuth()
		if !authOK {
			http.Error(writer, "Not authorized", http.StatusUnauthorized)
			return
		}

		if username != "username1" || password != "password1" {
			http.Error(writer, "Not authorized", http.StatusUnauthorized)
			return
		}

		httpSwagger.Handler()(writer, request)
	}
}
