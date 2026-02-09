package main

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

func ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "pong",
	})
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/ping", ping).Methods("GET")

	http.ListenAndServe(":8083", r)
}

