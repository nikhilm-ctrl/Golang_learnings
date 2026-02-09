package main

import (
	"errGroup/handler"
	"net/http"
)

func main() {
	http.HandleFunc("/profile", handler.Handler)
	http.ListenAndServe(":8080", nil)
}
