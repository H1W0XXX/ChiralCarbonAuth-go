package main

import (
	"log"
	"net/http"

	"chiralCarbonAuth/internal/app"
)

func main() {
	mux := http.NewServeMux()
	app.RegisterRoutes(mux)

	log.Println("Server listening on :28416")
	log.Fatal(http.ListenAndServe(":28416", mux))
}
