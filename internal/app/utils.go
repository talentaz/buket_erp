package app

import (
	"errors"
	"fmt"
	"net/http"

	"gitlab.com/mgpapikyan/fsongo/internal/middleware"
	"gitlab.com/mgpapikyan/fsongo/internal/model"
	"gorm.io/gorm"
)

const (
	layoutISO      = "2006-01-02"
	layoutDMY      = "02.01.2006"
	layoutMY       = "2006-01"
	layoutDateTime = "2006-01-02 15:04:05"
)

func (m *Manager) currentUser(req *http.Request) (*model.User, error) {
	currentUserLogin := req.Context().Value(middleware.UserLoginKeyCtx)

	user, err := m.userRepo.GetByLogin(fmt.Sprintf("%s", currentUserLogin))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found in ctx")
		}
		return nil, fmt.Errorf("err get user %w", err)
	}

	return user, nil
}
