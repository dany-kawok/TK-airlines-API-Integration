package main

import (
	"encoding/json"
	"fmt"
	"log"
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

	req := tk.ShoppingRequest{
		FlightRequest: tk.FlightRequest{
			FlightRequestOriginDestinationsCriteria: tk.FlightRequestOriginDestinationsCriteria{
				OriginDestCriteria: []tk.OriginDestCriteria{
					{
						CabinType: []tk.CabinType{
							{
								CabinTypeCode: "3",
								PrefLevel: tk.PrefLevel{
									PrefLevelCode: "Preferred",
								},
							},
						},
						DestArrivalCriteria: tk.DestArrivalCriteria{
							IATA_LocationCode: "AMS",
						},
						OriginDepCriteria: tk.OriginDepCriteria{
							Date:              "2027-05-12",
							IATA_LocationCode: "AMM",
						},
						OriginDestID: "OD1",
					},
					{CabinType: []tk.CabinType{
						{
							CabinTypeCode: "3",
							PrefLevel: tk.PrefLevel{
								PrefLevelCode: "Preferred",
							},
						},
					},
						DestArrivalCriteria: tk.DestArrivalCriteria{
							IATA_LocationCode: "AMM",
						},
						OriginDepCriteria: tk.OriginDepCriteria{
							Date:              "2027-05-30",
							IATA_LocationCode: "AMS",
						},
						OriginDestID: "OD2",
					},
				},
			},
		},
		PaxList: tk.PaxList{
			Pax: []tk.Pax{
				{
					PaxID: "PAX_1",
					PTC:   "ADT",
				},

				{
					PaxID: "PAX_2",
					PTC:   "CHD",
				},

				{
					PaxID: "PAX_3",
					PTC:   "INF",
				},
			},
		},
	}

	tkClient := tk.NewClient(loadConfig())

	offers, err := tkClient.AirShopping("ndcapitestagency", "ndc.shop.5", req)

	if err != nil {
		log.Fatalf("offers error: %v", err)
	}

	

	if len(offers) > 0 {
		out, _ := json.MarshalIndent(offers[1], "", "  ")
		fmt.Println(string(out))
	}

}
