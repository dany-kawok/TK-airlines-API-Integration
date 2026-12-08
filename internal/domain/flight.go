package domain

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type FlightOffer struct {
	OfferID    string
	TotalPrice string
	Currency   string
	Expiration string
	Journeys   []FlightJourney
	OfferItem  string
}

type FlightJourney struct {
	Duration  string
	CabinName string
	FareBrand string
	Segments  []FlightSegment
}
type FlightSegment struct {
	CarrierCode   string
	FlightNumber  string
	Origin        string
	Destination   string
	DepartureTime string
	ArrivalTime   string
}

type PassengerType string

const (
	ADT PassengerType = "ADT"
	CHD PassengerType = "CHD"
	INF PassengerType = "INF"
)

type CabinType string

const (
	Economy         CabinType = "Economy"
	Business        CabinType = "Business"
	First           CabinType = "First"
	EconomyPremium  CabinType = "EconomyPremium"
	BusinessPremium CabinType = "BusinessPremium"
	FirstPremium    CabinType = "FirstPremium"
)

type SearchRequest struct {
	Itineraries []Itinerary `json:"itineraries"`
	Passengers  []Passenger `json:"passengers"`
}
type Passenger struct {
	PassengerType PassengerType `json:"passengerType"`
	Quantity      int           `json:"quantity"`
}

type Itinerary struct {
	CabinType   CabinType `json:"cabinType"`
	TravelDate  string    `json:"travelDate"`
	Origin      string    `json:"origin"`
	Destination string    `json:"destination"`
}

type FlightProvider interface {
	Search(ctx context.Context, req SearchRequest) ([]FlightOffer, error)
}

func (r SearchRequest) Validate() error {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	var prevDate time.Time

	if len(r.Itineraries) == 0 {
		return errors.New("at least one itinerary is required")
	}

	if len(r.Passengers) == 0 {
		return errors.New("at least one passenger is required")
	}

	for i, itin := range r.Itineraries {
		if len(itin.Origin) != 3 {
			return fmt.Errorf("itinerary[%d]: origin %q must be a 3-letter IATA code", i, itin.Origin)
		}
		if len(itin.Destination) != 3 {
			return fmt.Errorf("itinerary[%d]: destination %q must be a 3-letter IATA code", i, itin.Destination)
		}
		if itin.Origin == itin.Destination {
			return fmt.Errorf("itinerary[%d]: origin and destination must not be the same (%s)", i, itin.Origin)
		}

		travelDate, err := time.Parse("2006-01-02", itin.TravelDate)
		if err != nil {
			return fmt.Errorf("itinerary[%d]: invalid travel date %q (expected YYYY-MM-DD)", i, itin.TravelDate)
		}
		if travelDate.Before(today) {
			return fmt.Errorf("itinerary[%d]: travel date %s must not be in the past", i, itin.TravelDate)
		}
		if i > 0 && travelDate.Before(prevDate) {
			return fmt.Errorf("itinerary[%d]: travel date %s cannot be before previous leg (%s)", i, itin.TravelDate, prevDate.Format("2006-01-02"))
		}
		prevDate = travelDate

		switch itin.CabinType {
		case Economy, Business, First, EconomyPremium, BusinessPremium, FirstPremium:
			// valid
		default:
			return fmt.Errorf("itinerary[%d]: invalid cabin type %q", i, itin.CabinType)
		}
	}

	adt, chd, inf := 0, 0, 0
	for _, pax := range r.Passengers {
		if pax.Quantity < 1 {
			return fmt.Errorf("passenger %s: quantity must be at least 1", pax.PassengerType)
		}
		switch pax.PassengerType {
		case ADT:
			adt += pax.Quantity
		case CHD:
			chd += pax.Quantity
		case INF:
			inf += pax.Quantity
		default:
			return fmt.Errorf("invalid passenger type %q (expected ADT, CHD, or INF)", pax.PassengerType)
		}
	}

	if adt < 1 {
		return errors.New("at least one adult (ADT) passenger is required")
	}
	if chd > adt*3 {
		return errors.New("maximum of 3 children per adult exceeded")
	}
	if adt+chd > 9 {
		return errors.New("maximum of 9 seated passengers (ADT + CHD) exceeded")
	}
	if inf > adt {
		return errors.New("number of infants (INF) cannot exceed number of adults (ADT)")
	}

	return nil
}
