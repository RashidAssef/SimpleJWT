package main

import (
	"net/http"

	"github.com/simpleJWT/database"
)

func main() {

	mux := http.NewServeMux()

	mux.Handle("POST /login", http.HandlerFunc(database.Jwt))

	http.ListenAndServe(":6000", mux)

}
