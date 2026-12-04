package tk

import (
	"encoding/xml"
)

type IATA_AirlineProfileRQ struct {
	XMLName  xml.Name `xml:"n1:IATA_AirlineProfileRQ"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`
	XmlnsN1  string   `xml:"xmlns:n1,attr"`
	XmlnsCns string   `xml:"xmlns:cns,attr"`

	DistributionChain DistributionChain `xml:"n1:DistributionChain"`
	PayloadAttributes PayloadAttributes `xml:"n1:PayloadAttributes"`
	Request           Request           `xml:"n1:Request"`
}

type Request struct {
	AirlineProfileFilterCriteria AirlineProfileFilterCriteria `xml:"cns:AirlineProfileFilterCriteria,omitempty"`
}

type AirlineProfileFilterCriteria struct {
	AirlineProfileCriteria AirlineProfileCriteria `xml:"cns:AirlineProfileCriteria"`
}
type AirlineProfileCriteria struct {
	OwnerCode string `xml:"cns:OwnerCode"`
}

func NewAirlineProfileRQ(correlationID, trxID, ownerCode string) IATA_AirlineProfileRQ {
	return IATA_AirlineProfileRQ{
		XmlnsXsi:          "http://www.w3.org/2001/XMLSchema-instance",
		XmlnsN1:           "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersMessage",
		XmlnsCns:          "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersCommonTypes",
		DistributionChain: defaultDistributionChain(),
		PayloadAttributes: PayloadAttributes{
			CorrelationID: correlationID,
			TrxID:         trxID,
		},
		Request: Request{
			AirlineProfileFilterCriteria: AirlineProfileFilterCriteria{
				AirlineProfileCriteria: AirlineProfileCriteria{
					OwnerCode: ownerCode,
				},
			},
		},
	}
}
