package main

import (
	"fmt"
	"log"
	"tk-api-first-glance/internal/tk"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

func main() {

	TKClient := tk.NewClient(loadConfig())
	routeMap, err := TKClient.GetAirlineProfile("1", "1-gnk-11580")
	if err != nil {
		log.Fatalf("response error: %v", err)
	}

	fmt.Println(routeMap.IsValid("SOF", "AMM"))

	fmt.Println(routeMap.IsValid("AMM", "SOF"))

}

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
