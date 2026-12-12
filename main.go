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

	// var flightProvider domain.FlightProvider = tk.NewClient(loadConfig())

	// ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	// defer cancel()

	// req := domain.SearchRequest{
	// 	Itineraries: []domain.Itinerary{
	// 		{
	// 			CabinType:   domain.Economy,
	// 			TravelDate:  "2027-05-12",
	// 			Origin:      "AMM",
	// 			Destination: "AMS",
	// 		},
	// 		{
	// 			CabinType:   domain.Economy,
	// 			TravelDate:  "2027-05-30",
	// 			Origin:      "AMS",
	// 			Destination: "AMM",
	// 		},
	// 	},
	// 	Passengers: []domain.Passenger{
	// 		{
	// 			PassengerType: domain.ADT,
	// 			Quantity:      3,
	// 		},
	// 		{
	// 			PassengerType: domain.CHD,
	// 			Quantity:      1,
	// 		},
	// 		{
	// 			PassengerType: domain.INF,
	// 			Quantity:      2,
	// 		},
	// 	},
	// }

	// offers, err := flightProvider.Search(ctx, req)

	// if err != nil {
	// 	log.Fatalf("error: %q", err)
	// }
	// if len(offers) > 0 {
	// 	out, _ := json.MarshalIndent(offers[1], "", "  ")
	// 	fmt.Println(string(out))
	// }

	//flightProvider := tk.NewClient(loadConfig())
	flightProvider := tk.NewMockClient("internal/tk/testdata/air_shopping_response.xml")
	handler := api.NewSearchHandler(flightProvider)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/flights/search", handler.HandleSearch)
	log.Println("Server starting on :8080...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}

}
