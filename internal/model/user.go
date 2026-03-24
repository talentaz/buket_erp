package model

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           int    `gorm:"primary_key" json:"id"`
	Name         string `json:"name"`
	Login        string `json:"login"`
	Password     string `json:"-"`
	Active       bool   `json:"active"`
	GroupID      int    `json:"group_id"`
	Group        *Group `gorm:"foreignkey:group_id;references:id" json:"group"`
	UserSettings string
	UserSort     string    `json:"user_sort"`
	UserFilter   string    `json:"user_filter"`
	Coefficient  float32   `json:"coefficient"`
	Transporting int       `json:"transporting"`
	CreatedAt    time.Time `json:"created_at"`
}

type Courier struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Login     string    `json:"login"`
	Active    bool      `json:"active"`
	GroupID   int       `json:"group_id"`
	CreatedAt time.Time `json:"created_at"`
}

func (u *User) EncodePassword(password string) (string, error) {
	pass, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(pass), nil
}

func (u *User) IsEqualPassword(password string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return false
	}

	return true
}
