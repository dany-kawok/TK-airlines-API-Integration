package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
	"tk-api-first-glance/internal/domain"
)

type OfferPriceHandler struct {
	flightProvider domain.FlightProvider
}

func NewOfferPriceHandler(p domain.FlightProvider) *OfferPriceHandler {
	return &OfferPriceHandler{flightProvider: p}
}

func (s *OfferPriceHandler) HandleOfferPrice(w http.ResponseWriter, r *http.Request) {

	var req domain.OfferPriceRQ
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request payload", http.StatusBadRequest)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	offers, err := s.flightProvider.OfferPrice(ctx, req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	// if len(offers) > 0 {
	// 	out, _ := json.MarshalIndent(offers[1], "", "  ")
	// 	fmt.Println(string(out))
	// }

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(offers)
}
