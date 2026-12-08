package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
	"tk-api-first-glance/internal/domain"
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

	var flightProvider domain.FlightProvider = tk.NewClient(loadConfig())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

	defer cancel()

	req := domain.SearchRequest{
		Itineraries: []domain.Itinerary{
			{
				CabinType:   domain.Economy,
				TravelDate:  "2027-05-12",
				Origin:      "AMM",
				Destination: "AMS",
			},
			{
				CabinType:   domain.Economy,
				TravelDate:  "2027-05-30",
				Origin:      "AMS",
				Destination: "AMM",
			},
		},
		Passengers: []domain.Passenger{
			{
				PassengerType: domain.ADT,
				Quantity:      3,
			},
			{
				PassengerType: domain.CHD,
				Quantity:      1,
			},
			{
				PassengerType: domain.INF,
				Quantity:      2,
			},
		},
	}

	offers, err := flightProvider.Search(ctx, req)

	if err != nil {
		log.Fatalf("error: %q", err)
	}
	if len(offers) > 0 {
		out, _ := json.MarshalIndent(offers[1], "", "  ")
		fmt.Println(string(out))
	}
	// req := tk.ShoppingRequest{
	// 	FlightRequest: tk.FlightRequest{
	// 		FlightRequestOriginDestinationsCriteria: tk.FlightRequestOriginDestinationsCriteria{
	// 			OriginDestCriteria: []tk.OriginDestCriteria{
	// 				{
	// 					CabinType: []tk.CabinType{
	// 						{
	// 							CabinTypeCode: "3",
	// 							PrefLevel: tk.PrefLevel{
	// 								PrefLevelCode: "Preferred",
	// 							},
	// 						},
	// 					},
	// 					DestArrivalCriteria: tk.DestArrivalCriteria{
	// 						IATA_LocationCode: "AMS",
	// 					},
	// 					OriginDepCriteria: tk.OriginDepCriteria{
	// 						Date:              "2027-05-12",
	// 						IATA_LocationCode: "AMM",
	// 					},
	// 					OriginDestID: "OD1",
	// 				},
	// 				{CabinType: []tk.CabinType{
	// 					{
	// 						CabinTypeCode: "3",
	// 						PrefLevel: tk.PrefLevel{
	// 							PrefLevelCode: "Preferred",
	// 						},
	// 					},
	// 				},
	// 					DestArrivalCriteria: tk.DestArrivalCriteria{
	// 						IATA_LocationCode: "AMM",
	// 					},
	// 					OriginDepCriteria: tk.OriginDepCriteria{
	// 						Date:              "2027-05-30",
	// 						IATA_LocationCode: "AMS",
	// 					},
	// 					OriginDestID: "OD2",
	// 				},
	// 			},
	// 		},
	// 	},
	// 	PaxList: tk.PaxList{
	// 		Pax: []tk.Pax{
	// 			{
	// 				PaxID: "PAX_1",
	// 				PTC:   "ADT",
	// 			},

	// 			{
	// 				PaxID: "PAX_2",
	// 				PTC:   "CHD",
	// 			},

	// 			{
	// 				PaxID: "PAX_3",
	// 				PTC:   "INF",
	// 			},
	// 		},
	// 	},
	// }

	// tkClient := tk.NewClient(loadConfig())

	// offers, err := tkClient.AirShopping("ndcapitestagency", "ndc.shop.5", req)

	// if err != nil {
	// 	log.Fatalf("offers error: %v", err)
	// }

	// if len(offers) > 0 {
	// 	out, _ := json.MarshalIndent(offers[1], "", "  ")
	// 	fmt.Println(string(out))
	// }

}
