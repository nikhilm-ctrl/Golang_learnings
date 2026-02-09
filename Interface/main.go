package main

import (
	"errors"
	"fmt"
)

type Account interface {
	WithDraw(amount float32) error
	Balance() float32
}

type Bank struct {
	Amount     float32
	Name       string
	AccountNum int
}

func (B *Bank) WithDraw(amount float32) error {
	if amount > B.Amount {
		return errors.New("No Balacnce")
	}
	B.Amount -= amount
	return nil
}

func (B *Bank) Balance() float32 {
	return B.Amount
}

func main() {

	var ass Account

	ass = &Bank{
		Amount:     4000,
		Name:       "Nikhi",
		AccountNum: 234,
	}

	fmt.Println("Inital Balance", ass.Balance())

	err:=ass.WithDraw(1109)
	if err!=nil{
		fmt.Println("withdrw failed",err)
		return
	}
	fmt.Println("After withdraw",ass.Balance())
}
