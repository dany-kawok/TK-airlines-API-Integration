package domain

type PassengerType string

const (
	ADT PassengerType = "ADT"
	CHD PassengerType = "CHD"
	INF PassengerType = "INF"
)

type CabinType string

const (
	Economy  CabinType = "ECONOMY"
	Business CabinType = "BUSINESS"
	First    CabinType = "FIRST"
)

type BaggageConcept string

const (
	BaggageConceptPiece  BaggageConcept = "PIECE"
	BaggageConceptWeight BaggageConcept = "WEIGHT"
)
