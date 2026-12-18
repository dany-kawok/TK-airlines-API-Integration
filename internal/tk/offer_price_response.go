package tk

import "encoding/xml"

type IATAOfferPriceRS struct {
	XMLName  xml.Name `xml:"IATA_OfferPriceRS"`
	Xmlns    string   `xml:"xmlns,attr"`
	Ns2      string   `xml:"ns2,attr"`
	Response struct {
		Ns0              string    `xml:"ns0,attr"`
		Ns3              string    `xml:"ns3,attr"`
		DataLists        DataLists `xml:"DataLists"`
		PaymentFunctions []struct {
			PaymentSupportedMethod []PaymentSupportedMethod `xml:"PaymentSupportedMethod"`
		} `xml:"PaymentFunctions"`
		PricedOffer struct {
			BaggageAssociations []struct {
				BaggageAllowanceRefID   string `xml:"BaggageAllowanceRefID"`
				OfferFlightAssociations struct {
					PaxSegmentReferences struct {
						PaxSegmentRefID []string `xml:"PaxSegmentRefID"`
					} `xml:"PaxSegmentReferences"`
				} `xml:"OfferFlightAssociations"`
				PaxRefID []string `xml:"PaxRefID"`
			} `xml:"BaggageAssociations"`
			JourneyOverview struct {
				JourneyPriceClass []struct {
					PaxJourneyRefID string `xml:"PaxJourneyRefID"`
					PriceClassRefID string `xml:"PriceClassRefID"`
				} `xml:"JourneyPriceClass"`
			} `xml:"JourneyOverview"`
			OfferExpirationTimeLimitDateTime string `xml:"OfferExpirationTimeLimitDateTime"`
			OfferID                          string `xml:"OfferID"`
			OfferItem                        struct {
				FareDetail []struct {
					FareComponent []struct {
						CancelRestrictions []struct {
							AllowedModificationInd string `xml:"AllowedModificationInd"`
							DescText               string `xml:"DescText"`
							JourneyStageCode       string `xml:"JourneyStageCode"`
						} `xml:"CancelRestrictions"`
						ChangeRestrictions []struct {
							AllowedModificationInd string `xml:"AllowedModificationInd"`
							DescText               string `xml:"DescText"`
							Fee                    struct {
								Amount struct {
									Text    string `xml:",chardata"`
									CurCode string `xml:"CurCode,attr"`
								} `xml:"Amount"`
							} `xml:"Fee"`
							JourneyStageCode string `xml:"JourneyStageCode"`
						} `xml:"ChangeRestrictions"`
						FareRule struct {
							Remark struct {
								RemarkText string `xml:"RemarkText"`
							} `xml:"Remark"`
						} `xml:"FareRule"`
						NegotiatedCode  string   `xml:"NegotiatedCode"`
						PaxSegmentRefID []string `xml:"PaxSegmentRefID"`
						Price           struct {
							EquivAmount struct {
								Text    string `xml:",chardata"`
								CurCode string `xml:"CurCode,attr"`
							} `xml:"EquivAmount"`
							TaxSummary struct {
								TotalTaxAmount struct {
									Text    string `xml:",chardata"`
									CurCode string `xml:"CurCode,attr"`
								} `xml:"TotalTaxAmount"`
							} `xml:"TaxSummary"`
							TotalAmount struct {
								Text    string `xml:",chardata"`
								CurCode string `xml:"CurCode,attr"`
							} `xml:"TotalAmount"`
						} `xml:"Price"`
					} `xml:"FareComponent"`
					PaxRefID string `xml:"PaxRefID"`
					Price    struct {
						EquivAmount struct {
							Text    string `xml:",chardata"`
							CurCode string `xml:"CurCode,attr"`
						} `xml:"EquivAmount"`
						TaxSummary struct {
							Tax []struct {
								Amount struct {
									Text    string `xml:",chardata"`
									CurCode string `xml:"CurCode,attr"`
								} `xml:"Amount"`
								TaxCode string `xml:"TaxCode"`
								TaxName string `xml:"TaxName"`
							} `xml:"Tax"`
							TotalTaxAmount struct {
								Text    string `xml:",chardata"`
								CurCode string `xml:"CurCode,attr"`
							} `xml:"TotalTaxAmount"`
						} `xml:"TaxSummary"`
						TotalAmount struct {
							Text    string `xml:",chardata"`
							CurCode string `xml:"CurCode,attr"`
						} `xml:"TotalAmount"`
					} `xml:"Price"`
				} `xml:"FareDetail"`
				MandatoryInd string `xml:"MandatoryInd"`
				OfferItemID  string `xml:"OfferItemID"`
				Price        struct {
					EquivAmount struct {
						Text    string `xml:",chardata"`
						CurCode string `xml:"CurCode,attr"`
					} `xml:"EquivAmount"`
					TaxSummary struct {
						TotalTaxAmount struct {
							Text    string `xml:",chardata"`
							CurCode string `xml:"CurCode,attr"`
						} `xml:"TotalTaxAmount"`
					} `xml:"TaxSummary"`
					TotalAmount struct {
						Text    string `xml:",chardata"`
						CurCode string `xml:"CurCode,attr"`
					} `xml:"TotalAmount"`
				} `xml:"Price"`
				Service []struct {
					OfferServiceAssociation struct {
						PaxJourneyRef struct {
							PaxJourneyRefID []string `xml:"PaxJourneyRefID"`
						} `xml:"PaxJourneyRef"`
						ServiceDefinitionRef struct {
							OfferFlightAssociations struct {
								PaxJourneyRef struct {
									PaxJourneyRefID []string `xml:"PaxJourneyRefID"`
								} `xml:"PaxJourneyRef"`
							} `xml:"OfferFlightAssociations"`
							ServiceDefinitionRefID string `xml:"ServiceDefinitionRefID"`
						} `xml:"ServiceDefinitionRef"`
					} `xml:"OfferServiceAssociation"`
					PaxRefID  []string `xml:"PaxRefID"`
					ServiceID string   `xml:"ServiceID"`
				} `xml:"Service"`
			} `xml:"OfferItem"`
			OwnerCode string `xml:"OwnerCode"`
		} `xml:"PricedOffer"`
	} `xml:"Response"`
	PayloadAttributes ResponsePayloadAttributes `xml:"PayloadAttributes"`
	Error             []NDCError                `xml:"Error"`
}

type PaymentSupportedMethod struct {
	PaymentRedirectionInd string `xml:"PaymentRedirectionInd"`
	PaymentTypeCode       string `xml:"PaymentTypeCode"`
}
