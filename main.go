package main

import (
	"log"
	"net/http"
	"tk-api-first-glance/internal/api"
	"tk-api-first-glance/internal/tk"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

func loadConfig() tk.TKConfig {

	if err := godotenv.Overload(); err != nil {
		log.Fatalf("Error loading .env: %v", err)
	}

	var tkConfig tk.TKConfig
	if err := env.Parse(&tkConfig); err != nil {
		log.Fatalf("Config error: %v", err)
	}

	return tkConfig
}

func main() {

	flightProvider := tk.NewClient(loadConfig())
	// flightProvider := tk.NewMockClient("internal/tk/testdata/air_shopping_response.xml")
	// flightProvider := tk.NewMockClient("internal/tk/testdata/amm_jfk_amm.xml")
	handler := api.NewSearchHandler(flightProvider)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/flights/search", handler.HandleSearch)
	log.Println("Server starting on :8080...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}

}
