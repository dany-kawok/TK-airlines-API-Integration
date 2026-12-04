package tk

import (
	"encoding/xml"
)

type IATA_AirShoppingRQ struct {
	XMLName  xml.Name `xml:"n1:IATA_AirShoppingRQ"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`
	XmlnsN1  string   `xml:"xmlns:n1,attr"`
	XmlnsCns string   `xml:"xmlns:cns,attr"`

	DistributionChain DistributionChain `xml:"n1:DistributionChain"`
	PayloadAttributes PayloadAttributes `xml:"n1:PayloadAttributes"`
	Request           ShoppingRequest   `xml:"n1:Request"`
}

type ShoppingRequest struct {
	FlightRequest FlightRequest `xml:"cns:FlightRequest"`

	PaxList PaxList `xml:"cns:PaxList"`
}

type FlightRequest struct {
	FlightRequestOriginDestinationsCriteria FlightRequestOriginDestinationsCriteria `xml:"cns:FlightRequestOriginDestinationsCriteria"`
}

type FlightRequestOriginDestinationsCriteria struct {
	OriginDestCriteria []OriginDestCriteria `xml:"cns:OriginDestCriteria"`
}

type OriginDestCriteria struct {
	CabinType           []CabinType         `xml:"cns:CabinType,omitempty"`
	DestArrivalCriteria DestArrivalCriteria `xml:"cns:DestArrivalCriteria"`
	OriginDepCriteria   OriginDepCriteria   `xml:"cns:OriginDepCriteria"`
	OriginDestID        string              `xml:"cns:OriginDestID"`
}

type CabinType struct {
	CabinTypeCode string    `xml:"cns:CabinTypeCode"`
	PrefLevel     PrefLevel `xml:"cns:PrefLevel"`
}

type PrefLevel struct {
	PrefLevelCode string `xml:"cns:PrefLevelCode"`
}

type DestArrivalCriteria struct {
	IATA_LocationCode string `xml:"cns:IATA_LocationCode"`
}

type OriginDepCriteria struct {
	Date              string `xml:"cns:Date"`
	IATA_LocationCode string `xml:"cns:IATA_LocationCode"`
}

type PaxList struct {
	Pax []Pax `xml:"cns:Pax"`
}
type Pax struct {
	PaxID string `xml:"cns:PaxID"`
	PTC   string `xml:"cns:PTC"`
}

func NewAirlineShoppingRQ(correlationID, trxID string, request ShoppingRequest) IATA_AirShoppingRQ {
	return IATA_AirShoppingRQ{
		XmlnsXsi:          "http://www.w3.org/2001/XMLSchema-instance",
		XmlnsN1:           "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersMessage",
		XmlnsCns:          "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersCommonTypes",
		DistributionChain: defaultDistributionChain(),
		PayloadAttributes: PayloadAttributes{
			CorrelationID: correlationID,
			PrimaryLangID: "EN",
			TrxID:         trxID,
			VersionNumber: "2023.3",
		},
		Request: request,
	}
}
