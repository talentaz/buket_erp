package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
	"gitlab.com/mgpapikyan/fsongo/internal/config"
)

type CtxKey string

const UserLoginKeyCtx CtxKey = "user_login"

const (
	tokenHeaderName = "x-token"
	jwtLoginKey     = "user"
)

type AuthMiddleware struct {
	cfg *config.Config
}

func NewAuth(cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{cfg: cfg}
}

type Err struct {
	Error string `json:"error"`
}

func (a *AuthMiddleware) Auth(next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
		var header = r.Header.Get(tokenHeaderName)
		header = strings.TrimSpace(header)

		if header == "" {
			w.WriteHeader(http.StatusForbidden)
			if err := json.NewEncoder(w).Encode(&Err{Error: "error parse token"}); err != nil {
				logrus.Error("error auth ", err)
			}
			return
		}

		claimsMap := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(header, claimsMap, func(token *jwt.Token) (interface{}, error) {
			// Validate the signing algorithm - only allow HMAC algorithms
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(a.cfg.AppKey), nil
		})

		if err != nil {
			w.WriteHeader(http.StatusForbidden)
			if errEncode := json.NewEncoder(w).Encode(&Err{Error: "error get token"}); errEncode != nil {
				logrus.Error("error auth ", errEncode)
			}
			return
		}

		// Validate token is valid
		if !token.Valid {
			w.WriteHeader(http.StatusForbidden)
			if errEncode := json.NewEncoder(w).Encode(&Err{Error: "error invalid token"}); errEncode != nil {
				logrus.Error("error auth ", errEncode)
			}
			return
		}

		key, ok := claimsMap[jwtLoginKey]
		if !ok {
			logrus.Error("error auth jwt user key is empty")
			w.WriteHeader(http.StatusForbidden)
			if err := json.NewEncoder(w).Encode(&Err{Error: "error user key is empty"}); err != nil {
				logrus.Error("error auth ", err)
			}
			return
		}

		userLogin := fmt.Sprintf("%s", key)
		ctx := context.WithValue(r.Context(), UserLoginKeyCtx, userLogin)

		next(w, r.WithContext(ctx), params)
	}
}
