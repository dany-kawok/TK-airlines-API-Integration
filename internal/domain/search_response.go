package domain

type SearchResponse struct {
	SearchID     string        `json:"searchId"`
	Provider     string        `json:"provider"`
	OfferCount   int           `json:"offerCount"`
	FlightOffers []FlightOffer `json:"flightOffers"`
}

type FlightOffer struct {
	OfferID           string           `json:"offerId"`
	Supplier          string           `json:"supplier"`
	ExpiresAt         string           `json:"expiresAt"`
	TotalPrice        float64          `json:"totalPrice"`
	BaseFare          float64          `json:"baseFare"`
	TaxPrice          float64          `json:"taxPrice"`
	Currency          string           `json:"currency"`
	ValidatingCarrier string           `json:"validatingCarrier"`
	PriceBreakdown    []PriceBreakdown `json:"priceBreakdown"`
	Penalties         []PenaltyRule    `json:"penalties,omitempty"`
	Journeys          []FlightJourney  `json:"journeys"`
}

type PriceBreakdown struct {
	OfferItemID   string        `json:"offerItemId"`
	PassengerType PassengerType `json:"passengerType"`
	Quantity      int           `json:"quantity"`
	UnitBase      float64       `json:"unitBase"`
	UnitTax       float64       `json:"unitTax"`
	UnitTotal     float64       `json:"unitTotal"`
	TotalAmount   float64       `json:"totalAmount"`
}

type PenaltyRule struct {
	Type     string  `json:"type"`
	Timing   string  `json:"timing,omitempty"`
	Status   string  `json:"status"`
	Amount   float64 `json:"amount,omitempty"`
	Currency string  `json:"currency,omitempty"`
}

type FlightJourney struct {
	Direction     string          `json:"direction"` // "OUTBOUND" | "RETURN" | "MULTI"
	Duration      string          `json:"duration"`
	Stops         int             `json:"stops"`
	Cabin         CabinType       `json:"cabin"`
	FareBrand     string          `json:"fareBrand"`
	FareBasisCode string          `json:"fareBasisCode"`
	Segments      []FlightSegment `json:"segments"`
} ///////////

type FlightSegment struct {
	SegmentID           string           `json:"segmentId"`
	MarketingCarrier    string           `json:"marketingCarrier"`
	OperatingCarrier    string           `json:"operatingCarrier"`
	FlightNumber        string           `json:"flightNumber"`
	Origin              string           `json:"origin"`
	OriginTerminal      string           `json:"originTerminal,omitempty"`
	Destination         string           `json:"destination"`
	DestinationTerminal string           `json:"destinationTerminal,omitempty"`
	DepartureTime       string           `json:"departureTime"`
	ArrivalTime         string           `json:"arrivalTime"`
	Duration            string           `json:"duration"`
	LayoverDuration     string           `json:"layoverDuration,omitempty"`
	AircraftType        AircraftType     `json:"aircraftType,omitempty"`
	BookingClass        string           `json:"bookingClass,omitempty"`
	Baggage             []SegmentBaggage `json:"baggage"`
	Legs                []FlightLeg      `json:"legs,omitempty"`
}
type FlightLeg struct {
	Origin        string       `json:"origin"`
	Destination   string       `json:"destination"`
	DepartureTime string       `json:"departureTime"`
	ArrivalTime   string       `json:"arrivalTime"`
	AircraftType  AircraftType `json:"aircraftType:"`
}

type AircraftType struct {
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
}

type SegmentBaggage struct {
	PassengerType PassengerType `json:"passengerType"`
	Checked       BaggageSpec   `json:"checked"`
	CarryOn       BaggageSpec   `json:"carryOn"`
}

type BaggageSpec struct {
	Concept           BaggageConcept `json:"concept"`
	Pieces            int            `json:"pieces,omitempty"`
	MaxWeightPerPiece float64        `json:"maxWeightPerPiece,omitempty"`
	TotalWeight       float64        `json:"totalWeight"`
	Unit              string         `json:"unit"`
	DisplayText       string         `json:"displayText"`
}
