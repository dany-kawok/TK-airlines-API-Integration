package tk

// import "encoding/xml"

// type IATAOfferPriceRQ struct {
// 	XMLName           xml.Name          `xml:"n1:IATA_OfferPriceRQ"`
// 	XmlnsXsi          string            `xml:"xmlns:xsi,attr"`
// 	XmlnsN1           string            `xml:"xmlns:n1,attr"`
// 	XmlnsCns          string            `xml:"xmlns:cns,attr"`
// 	DistributionChain DistributionChain `xml:"n1:DistributionChain"`
// 	PayloadAttributes PayloadAttributes `xml:"n1:PayloadAttributes"`
// 	POS               POS               `xml:"n1:POS"`
// 	Request           OfferPriceRequest `xml:"n1:Request"`
// }

// type OfferPriceRequest struct {
// 	PricedOffer PricedOffer `xml:"cns:PricedOffer"`
// }

// type PricedOffer struct {
// 	SelectedOfferList SelectedOfferList `xml:"cns:SelectedOfferList"`
// }

// type SelectedOfferList struct {
// 	SelectedOffer SelectedOffer `xml:"cns:SelectedOffer"`
// }

// type SelectedOffer struct {
// 	OfferRefID        string            `xml:"cns:OfferRefID"`
// 	OwnerCode         string            `xml:"cns:OwnerCode"`
// 	SelectedOfferItem SelectedOfferItem `xml:"cns:SelectedOfferItem"`
// }

// type SelectedOfferItem struct {
// 	OfferItemRefID string   `xml:"cns:OfferItemRefID"`
// 	PaxRefID       []string `xml:"cns:PaxRefID"`
// }

// func NewOfferPriceRQ(correlationID, trxID, offerID, offerItemID string, paxIDs []string) IATAOfferPriceRQ {
// 	return IATAOfferPriceRQ{
// 		XmlnsXsi:          "http://www.w3.org/2001/XMLSchema-instance",
// 		XmlnsN1:           "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersMessage",
// 		XmlnsCns:          "http://www.iata.org/IATA/2015/EASD/00/IATA_OffersAndOrdersCommonTypes",
// 		DistributionChain: defaultDistributionChain(), // match your existing helper/struct from AirShoppingRQ
// 		PayloadAttributes: newPayloadAttributes(correlationID, trxID),
// 		POS:               defaultPOS(),
// 		Request: OfferPriceRequest{
// 			PricedOffer: PricedOffer{
// 				SelectedOfferList: SelectedOfferList{
// 					SelectedOffer: SelectedOffer{
// 						OfferRefID: offerID,
// 						OwnerCode:  "TK",
// 						SelectedOfferItem: SelectedOfferItem{
// 							OfferItemRefID: offerItemID,
// 							PaxRefID:       paxIDs,
// 						},
// 					},
// 				},
// 			},
// 		},
// 	}
// }
