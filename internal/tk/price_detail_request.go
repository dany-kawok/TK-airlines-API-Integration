package tk

import (
	"encoding/xml"
	"errors"
	"fmt"
	"time"
	//"time"
)

type IATA_OfferPriceRQ struct {
	XMLName  xml.Name `xml:"n1:IATA_OfferPriceRQ"`
	XmlnsXsi string   `xml:"xmlns:xsi,attr"`
	XmlnsN1  string   `xml:"xmlns:n1,attr"`
	XmlnsCns string   `xml:"xmlns:cns,attr"`

	DistributionChain DistributionChain `xml:"n1:DistributionChain"`
	PayloadAttributes PayloadAttributes `xml:"n1:PayloadAttributes"`
	POS               POS               `xml:"n1:POS"`
	Request           OfferPriceRQ      `xml:"n1:Request"`
}
type POS struct {
	City City `xml:"cns:City"`

	Country Country `xml:"cns:Country"`

	RequestTime string `xml:"cns:RequestTime"`
}

type City struct {
	IATA_LocationCode string `xml:"cns:IATA_LocationCode"`
}

type Country struct {
	CountryCode string `xml:"cns:CountryCode"`
}

type OfferPriceRQ struct {
	DataLists   OfferPriceDataLists `xml:"cns:DataLists"`
	PricedOffer PricedOfferRequest  `xml:"cns:PricedOffer"`
}

type OfferPriceDataLists struct {
	PaxList OfferPricePaxList `xml:"cns:PaxList"`
}

type OfferPricePaxList struct {
	Pax []OfferPricePax `xml:"cns:Pax"`
}

type OfferPricePax struct {
	PaxID    string `xml:"cns:PaxID"`
	PaxRefID string `xml:"cns:PaxRefID,omitempty"`
	PTC      string `xml:"cns:PTC"`
}

type PricedOfferRequest struct {
	SelectedOfferList SelectedOfferList `xml:"cns:SelectedOfferList"`
}

type SelectedOfferList struct {
	SelectedOffer []SelectedOffer `xml:"cns:SelectedOffer"`
}

type SelectedOffer struct {
	OfferRefID        string              `xml:"cns:OfferRefID"`
	OwnerCode         string              `xml:"cns:OwnerCode"`
	SelectedOfferItem []SelectedOfferItem `xml:"cns:SelectedOfferItem"`
}

type SelectedOfferItem struct {
	OfferItemRefID string   `xml:"cns:OfferItemRefID"`
	PaxRefIDs      []string `xml:"cns:PaxRefID"`
}

type OfferPriceInput struct {
	OfferID     string
	OfferItemID string
	Adults      int
	Children    int
	Infants     int
}

var (
	ErrInvalidPassengerCount = errors.New("tk: at least one adult is required and passenger counts cannot be negative")
	ErrTooManyInfants        = errors.New("tk: number of lap infants cannot exceed number of adults")
)

func NewOfferPriceRQ(correlationID, trxID string, in OfferPriceInput) IATA_OfferPriceRQ {
	now := time.Now().UTC().Format(time.RFC3339)
	paxes, paxRefs, err := buildOfferPricePaxes(in.Adults, in.Children, in.Infants)

	if err != nil {
		return IATA_OfferPriceRQ{}
	}
	return IATA_OfferPriceRQ{
		XmlnsXsi:          "http://www.w3.org/2001/XMLSchema-instance",
		XmlnsN1:           "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersMessage",
		XmlnsCns:          "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersCommonTypes",
		DistributionChain: defaultDistributionChain(),
		PayloadAttributes: PayloadAttributes{
			CorrelationID: correlationID,
			PrimaryLangID: "EN",
			Timestamp:     now,
			TrxID:         trxID,
			VersionNumber: "2021.3",
		},
		POS: POS{
			City:        City{IATA_LocationCode: "AMM"},
			Country:     Country{CountryCode: "JO"},
			RequestTime: now,
		},
		Request: OfferPriceRQ{
			DataLists: OfferPriceDataLists{
				PaxList: OfferPricePaxList{Pax: paxes},
			},
			PricedOffer: PricedOfferRequest{
				SelectedOfferList: SelectedOfferList{
					SelectedOffer: []SelectedOffer{
						{
							OfferRefID: in.OfferID,
							OwnerCode:  "TK",
							SelectedOfferItem: []SelectedOfferItem{
								{
									OfferItemRefID: in.OfferItemID,
									PaxRefIDs:      paxRefs,
								},
							},
						},
					},
				},
			},
		},
	}
}

func buildOfferPricePaxes(adults, children, infants int) ([]OfferPricePax, []string, error) {
	if adults < 1 || children < 0 || infants < 0 {
		return nil, nil, ErrInvalidPassengerCount
	}
	if infants > adults {
		return nil, nil, ErrTooManyInfants
	}

	total := adults + children + infants
	paxList := make([]OfferPricePax, 0, total)
	paxRefIDs := make([]string, 0, total)

	addPax := func(ptc string) string {
		id := fmt.Sprintf("PAX_%d", len(paxList)+1)
		paxList = append(paxList, OfferPricePax{PaxID: id, PTC: ptc})
		paxRefIDs = append(paxRefIDs, id)
		return id
	}

	for range adults {
		addPax("ADT")
	}
	for range children {
		addPax("CHD")
	}
	for i := range infants {
		infantID := addPax("INF")
		paxList[i].PaxRefID = infantID
	}

	return paxList, paxRefIDs, nil
}
