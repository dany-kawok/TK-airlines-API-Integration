package tk

import "encoding/xml"

type IATAAirShoppingRS struct {
	XMLName  xml.Name `xml:"IATA_AirShoppingRS"`
	Xmlns    string   `xml:"xmlns,attr"`
	Ns2      string   `xml:"ns2,attr"`
	Response struct {
		Ns0         string    `xml:"ns0,attr"`
		Ns3         string    `xml:"ns3,attr"`
		DataLists   DataLists `xml:"DataLists"`
		OffersGroup struct {
			CarrierOffers struct {
				Offer []struct {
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
					OfferItem                        []struct {
						FareDetail []struct {
							FareComponent []struct {
								ChangeRestrictions struct {
									Fee struct {
										Amount struct {
											Text    string `xml:",chardata"`
											CurCode string `xml:"CurCode,attr"`
										} `xml:"Amount"`
									} `xml:"Fee"`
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
								RBD struct {
									RBDCode string `xml:"RBD_Code"`
								} `xml:"RBD"`
								CancelRestrictions struct {
									Fee struct {
										Amount struct {
											Text    string `xml:",chardata"`
											CurCode string `xml:"CurCode,attr"`
										} `xml:"Amount"`
									} `xml:"Fee"`
								} `xml:"CancelRestrictions"`
							} `xml:"FareComponent"`
							PaxRefID []string `xml:"PaxRefID"`
							Price    struct {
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
					OwnerCode          string   `xml:"OwnerCode"`
					PenaltyRefID       []string `xml:"PenaltyRefID"`
					PTCOfferParameters []struct {
						PaxRefID         []string `xml:"PaxRefID"`
						PTCPricedCode    string   `xml:"PTC_PricedCode"`
						PTCRequestedCode string   `xml:"PTC_RequestedCode"`
					} `xml:"PTC_OfferParameters"`
				} `xml:"Offer"`
			} `xml:"CarrierOffers"`
		} `xml:"OffersGroup"`
	} `xml:"Response"`
	DistributionChain ResponseDistributionChain `xml:"DistributionChain"`
	PayloadAttributes ResponsePayloadAttributes `xml:"PayloadAttributes"`
	Error             []NDCError                `xml:"Error"`
}
