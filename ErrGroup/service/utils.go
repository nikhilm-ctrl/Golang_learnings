package service

import (
	"context"
	"errGroup/model"
	"time"
)

func FetchUser(ctx context.Context) (model.User, error) {
	select {
	case <-time.After(100 * time.Millisecond):
		return model.User{ID: "u123"}, nil
	case <-ctx.Done():
		return model.User{}, ctx.Err()
	}
}

func FetchOrders(ctx context.Context) (model.Order, error) {
	select {
	case <-time.After(200 * time.Millisecond):
		return model.Order{"order1", "order2"}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func FetchWallet(ctx context.Context) (model.Wallet, error) {
	select {
	case <-time.After(150 * time.Millisecond):
		return model.Wallet{Balance: 500}, nil 
	case <-ctx.Done():
		return model.Wallet{}, ctx.Err()
	}
}


