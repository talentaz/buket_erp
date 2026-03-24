package model

import "time"

// type ClientType string

// const (
// 	InvalidClientType      ClientType = "invalid"
// 	IndividualClientType   ClientType = "individual"
// 	LegalClientType        ClientType = "legal"
// 	CounterPartyClientType ClientType = "counter_party"
// 	OurClientType          ClientType = "our"
// 	RetailBuyerClientType  ClientType = "retail_bayer"
// )

type Client struct {
	ID           int       `gorm:"primary_key" json:"id"`
	Name         string    `json:"name"`
	Phone        string    `json:"phone"`
	Address      string    `json:"address"`
	Floor        string    `json:"floor"`
	FlatNumber   string    `json:"flat_number"`
	Entrance     string    `json:"entrance"`
	BirthDay     time.Time `json:"birth_day"`
	Active       bool      `json:"active"`
	Sale         int       `json:"sale"`
	Limit        int       `json:"limit"`
	ClientTypeID int       `json:"client_type_id"`
	Bill         int       `json:"bill"`
	Comment      string    `json:"comment"`
	CreatedAt    time.Time `json:"created_at"`
	IsDeleted    bool      `json:"is_deleted"`
}

type ClientType struct {
	ID     int    `gorm:"primary_key" json:"id"`
	Name   string `json:"name"`
	Code   string `json:"code"`
	Active bool   `json:"active"`
}
