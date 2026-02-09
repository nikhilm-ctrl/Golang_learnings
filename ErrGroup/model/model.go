package model

type User struct {
	ID string `json:"id"`
}

type Order []string

type Wallet struct {
	Balance int `json:"balance"`
}
