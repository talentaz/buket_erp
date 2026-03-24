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

type Page struct {
	ID        int       `gorm:"primary_key" json:"id"`
	Name      string    `json:"name"`
	Url       string    `json:"url"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}
