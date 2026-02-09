package handler

import (
	"encoding/json"
	"errGroup/model"
	"errGroup/service"
	"net/http"

	"golang.org/x/sync/errgroup"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	g, ctx := errgroup.WithContext(r.Context())

	var user model.User
	var orders model.Order
	var wallet model.Wallet

	g.Go(func() error {
		var err error
		user, err = service.FetchUser(ctx)
		return err
	})

	g.Go(func() error {
		var err error
		orders, err = service.FetchOrders(ctx)
		return err
	})

	g.Go(func() error {
		var err error
		wallet, err = service.FetchWallet(ctx)
		return err
	})

	if err := g.Wait(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]any{
		"user":   user,
		"orders": orders,
		"wallet": wallet,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}








