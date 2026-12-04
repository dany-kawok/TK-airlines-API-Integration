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

type DistributionChain struct {
	DistributionChainLinks []DistributionChainLink `xml:"cns:DistributionChainLink"`
}

type DistributionChainLink struct {
	Ordinal          int               `xml:"cns:Ordinal,omitempty"`
	OrgRole          string            `xml:"cns:OrgRole,omitempty"`
	ParticipatingOrg *ParticipatingOrg `xml:"cns:ParticipatingOrg,omitempty"`
	SalesAgent       *SalesAgent       `xml:"cns:SalesAgent,omitempty"`
	SalesBranch      *SalesBranch      `xml:"cns:SalesBranch,omitempty"`
}

type ParticipatingOrg struct {
	Name  string `xml:"cns:Name,omitempty"`
	OrgID string `xml:"cns:OrgID"`
}

type SalesAgent struct {
	SalesAgentId string `xml:"cns:SalesAgentID"`
}
type SalesBranch struct {
	SalesBranchId string `xml:"cns:SalesBranchID"`
}

type PayloadAttributes struct {
	CorrelationID string `xml:"cns:CorrelationID,omitempty"`
	TrxID         string `xml:"cns:TrxID,omitempty"`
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

func defaultDistributionChain() DistributionChain {
	return DistributionChain{
		DistributionChainLinks: []DistributionChainLink{
			{
				Ordinal: 1,
				OrgRole: "Seller",
				ParticipatingOrg: &ParticipatingOrg{
					Name:  "TKDirect",
					OrgID: "251711761",
				},
				SalesAgent:  &SalesAgent{SalesAgentId: "WS"},
				SalesBranch: &SalesBranch{SalesBranchId: "9RC"},
			},
			{
				Ordinal: 2,
				OrgRole: "Carrier",
				ParticipatingOrg: &ParticipatingOrg{
					OrgID: "TK",
				},
			},
		},
	}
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
