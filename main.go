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

	// flightProvider := tk.NewClient(loadConfig())
	flightProvider := tk.NewMockClient("internal/tk/testdata/offer_price_response_AMM_BCN_AMM.xml")
	// // flightProvider := tk.NewMockClient("internal/tk/testdata/amm_jfk_amm.xml")
	handlerSearch := api.NewSearchHandler(flightProvider)
	handlerOfferPrice := api.NewOfferPriceHandler(flightProvider)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/flights/search", handlerSearch.HandleSearch)
	mux.HandleFunc("POST /api/v1/flights/offer-price", handlerOfferPrice.HandleOfferPrice)
	log.Println("Server starting on :8080...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}

	// offerInput := tk.OfferPriceInput{
	// 	OfferID:     "XXXXXXXXXXXXX",
	// 	OfferItemID: "XXXXXXXXXXXX-1",
	// 	Adults:      3,
	// 	Children:    2,
	// 	Infants:     2,
	// }

	// xx := tk.NewOfferPriceRQ("dannny", "gogo", offerInput)

	// out, err := xml.MarshalIndent(xx, "", "  ")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Println(string(out))

}
