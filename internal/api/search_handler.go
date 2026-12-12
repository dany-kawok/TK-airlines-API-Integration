package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
	"tk-api-first-glance/internal/domain"
)

type SearchHandler struct {
	flightProvider domain.FlightProvider
}

func NewSearchHandler(p domain.FlightProvider) *SearchHandler {
	return &SearchHandler{flightProvider: p}
}

func (s *SearchHandler) HandleSearch(w http.ResponseWriter, r *http.Request) {

	var req domain.SearchRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request payload", http.StatusBadRequest)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	offers, err := s.flightProvider.Search(ctx, req)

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
