package tk

import (
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
	"time"
	"tk-api-first-glance/internal/domain"
)

var cabinTypeCodes = map[domain.CabinType]string{
	domain.First:    "1",
	domain.Business: "2",
	domain.Economy:  "3",
}

var penaltyTypeMap = map[string]string{
	"Change":       "CHANGE",
	"Cancellation": "REFUND",
}

func mapAirShoppingRQ(req domain.SearchRequest) (ShoppingRequest, error) {
	odc := []OriginDestCriteria{}

	for i, itin := range req.Itineraries {

		code, ok := cabinTypeCodes[itin.CabinType]
		if !ok {
			return ShoppingRequest{}, fmt.Errorf("unsupported cabin type: %s", itin.CabinType)
		}
		odc = append(odc, OriginDestCriteria{
			CabinType:           []CabinType{{CabinTypeCode: code, PrefLevel: PrefLevel{PrefLevelCode: "Preferred"}}},
			DestArrivalCriteria: DestArrivalCriteria{IATA_LocationCode: itin.Destination},
			OriginDepCriteria:   OriginDepCriteria{IATA_LocationCode: itin.Origin, Date: itin.TravelDate},
			OriginDestID:        fmt.Sprintf("OD%d", i+1),
		})
	}
	passengers := []Pax{}
	paxCount := 0
	for _, passenger := range req.Passengers {

		for i := 1; i <= passenger.Quantity; i++ {
			paxCount++
			passengers = append(passengers, Pax{PaxID: fmt.Sprintf("PAX_%d", paxCount), PTC: string(passenger.PassengerType)})
		}
	}
	return ShoppingRequest{
		FlightRequest: FlightRequest{FlightRequestOriginDestinationsCriteria: FlightRequestOriginDestinationsCriteria{
			OriginDestCriteria: odc,
		}},
		PaxList: PaxList{Pax: passengers},
	}, nil
}

func mapAirShoppingRS(rs *IATAAirShoppingRS) []domain.FlightOffer {

	// 1- marketing segments
	marketingSegments := make(map[string]DatedMarketingSegment, len(rs.Response.DataLists.DatedMarketingSegmentList))
	for _, seg := range rs.Response.DataLists.DatedMarketingSegmentList {
		marketingSegments[seg.DatedMarketingSegmentId] = seg
	}

	operatingSegments := make(map[string]DatedOperatingSegment, len(rs.Response.DataLists.DatedOperatingSegmentList))
	for _, opSeg := range rs.Response.DataLists.DatedOperatingSegmentList {
		operatingSegments[opSeg.DatedOperatingSegmentId] = opSeg
	}

	operatingLegsList := make(map[string]DatedOperatingLeg, len(rs.Response.DataLists.DatedOperatingLegList))
	for _, opLeg := range rs.Response.DataLists.DatedOperatingLegList {
		operatingLegsList[opLeg.DatedOperatingLegID] = opLeg
	}

	// 2- Pax Journey
	paxJourney := make(map[string]PaxJourney, len(rs.Response.DataLists.PaxJourneyList))
	for _, journey := range rs.Response.DataLists.PaxJourneyList {
		paxJourney[journey.PaxJourneyID] = journey
	}

	// 3- Price Class
	priceClass := make(map[string]PriceClass, len(rs.Response.DataLists.PriceClassList))
	for _, price := range rs.Response.DataLists.PriceClassList {
		priceClass[price.PriceClassID] = price
	}

	paxSegment := make(map[string]string, len(rs.Response.DataLists.PaxSegmentList))
	for _, segment := range rs.Response.DataLists.PaxSegmentList {
		paxSegment[segment.PaxSegmentID] = segment.DatedMarketingSegmentRefId
	}

	baggageAllowanceList := make(map[string]BaggageAllowance, len(rs.Response.DataLists.BaggageAllowanceList))
	for _, baggage := range rs.Response.DataLists.BaggageAllowanceList {
		baggageAllowanceList[baggage.BaggageAllowanceID] = baggage
	}

	passengerTypeList := make(map[string]domain.PassengerType, len(rs.Response.DataLists.PaxList))
	for _, pax := range rs.Response.DataLists.PaxList {
		passengerTypeList[pax.PaxID] = domain.PassengerType(pax.PTC)
	}

	penaltiesList := make(map[string]Penalty, len(rs.Response.DataLists.PenaltyList))
	for _, penalty := range rs.Response.DataLists.PenaltyList {
		penaltiesList[penalty.PenaltyID] = penalty
	}

	journeyOrderMap := make(map[string]int, len(rs.Response.DataLists.OriginDestList))
	for i, journeyOrder := range rs.Response.DataLists.OriginDestList {
		for _, paxJourneyRefID := range journeyOrder.PaxJourneyRefID {
			journeyOrderMap[paxJourneyRefID] = i + 1
		}
	}
	var offers []domain.FlightOffer

	for _, offer := range rs.Response.OffersGroup.CarrierOffers.Offer {

		type segPaxKey struct {
			segID   string
			paxType domain.PassengerType
		}

		baggageAcc := make(map[segPaxKey]domain.SegmentBaggage)

		for _, assoc := range offer.BaggageAssociations {
			bagItem, ok := baggageAllowanceList[assoc.BaggageAllowanceRefID]
			if !ok {
				continue
			}

			var spec domain.BaggageSpec
			spec.Concept = domain.BaggageConceptWeight
			spec.MaxWeightPerPiece, _ = strconv.ParseFloat(bagItem.WeightAllowance.MaximumWeightMeasure, 64)
			spec.TotalWeight, _ = strconv.ParseFloat(bagItem.WeightAllowance.TotalMaximumWeightMeasure, 64)
			spec.Unit = bagItem.WeightAllowance.WeightUnitOfMeasurement

			if bagItem.PieceAllowance.TotalQty != "" {
				spec.Concept = domain.BaggageConceptPiece
				spec.Pieces, _ = strconv.Atoi(bagItem.PieceAllowance.TotalQty)
			}

			for _, segID := range assoc.OfferFlightAssociations.PaxSegmentReferences.PaxSegmentRefID {
				for _, paxRefID := range assoc.PaxRefID {
					paxType, exists := passengerTypeList[paxRefID]
					if !exists {
						continue
					}

					key := segPaxKey{segID: segID, paxType: paxType}
					entry := baggageAcc[key]

					entry.PassengerType = paxType

					switch bagItem.TypeCode {
					case "Checked":
						entry.Checked = spec
					case "CarryOn":
						entry.CarryOn = spec
					}

					baggageAcc[key] = entry
				}
			}
		}

		// 3. Group by segID so the segment loop can do a simple O(1) lookup
		segmentBaggageMap := make(map[string][]domain.SegmentBaggage)
		for key, segBag := range baggageAcc {
			segmentBaggageMap[key.segID] = append(segmentBaggageMap[key.segID], segBag)
		}
		if len(offer.OfferItem) == 0 {
			continue
		}

		rbdMap := make(map[string]string)
		if len(offer.OfferItem[0].FareDetail) > 0 {
			for _, fareComponent := range offer.OfferItem[0].FareDetail[0].FareComponent {
				codes := strings.Split(fareComponent.RBD.RBDCode, ",")
				for i, segID := range fareComponent.PaxSegmentRefID {
					if i < len(codes) {
						rbdMap[segID] = strings.TrimSpace(codes[i])
					} else if len(codes) > 0 {
						rbdMap[segID] = strings.TrimSpace(codes[0])
					}
				}
			}
		}

		var offerPenalties []domain.PenaltyRule
		hasRefund := false

		for _, offerPenalty := range offer.PenaltyRefID {
			pen, ok := penaltiesList[offerPenalty]
			if !ok {
				continue
			}
			amount, err := strconv.ParseFloat(pen.Price.TotalAmount.Text, 64)
			if err != nil {
				log.Printf("penalty amount parse error (%s): %v", offerPenalty, err)
			}

			status := "FREE"
			if amount > 0 {
				status = "WITH_FEE"
			}

			var timing string
			lowerDesc := strings.ToLower(pen.DescText)
			switch {
			case strings.Contains(lowerDesc, "before departure"):
				timing = "BEFORE_DEPARTURE"
			case strings.Contains(lowerDesc, "after departure"):
				timing = "AFTER_DEPARTURE"
			}

			ruleType := penaltyTypeMap[pen.TypeCode]
			if ruleType == "REFUND" {
				hasRefund = true
			}
			offerPenalties = append(offerPenalties, domain.PenaltyRule{
				Type:     ruleType,
				Timing:   timing,
				Status:   status,
				Amount:   amount,
				Currency: pen.Price.TotalAmount.CurCode,
			})
		}

		if !hasRefund {
			offerPenalties = append(offerPenalties, domain.PenaltyRule{
				Type:   "REFUND",
				Status: "NOT_ALLOWED",
			})
		}

		var priceBreakdowns []domain.PriceBreakdown
		for _, FareDetail := range offer.OfferItem[0].FareDetail {
			if len(FareDetail.PaxRefID) == 0 {
				continue
			}
			paxQuantity := len(FareDetail.PaxRefID)
			unitBase, err := strconv.ParseFloat(FareDetail.Price.EquivAmount.Text, 64)
			if err != nil {
				log.Println("Conversion error: %w", err)
			}
			unitTax, err := strconv.ParseFloat(FareDetail.Price.TaxSummary.TotalTaxAmount.Text, 64)
			if err != nil {
				log.Println("Conversion error: %w", err)
			}
			unitTotal, err := strconv.ParseFloat(FareDetail.Price.TotalAmount.Text, 64)
			if err != nil {
				log.Println("Conversion error: %w", err)
			}
			priceBreakdowns = append(priceBreakdowns, domain.PriceBreakdown{
				OfferItemID:   offer.OfferItem[0].OfferItemID,
				PassengerType: passengerTypeList[FareDetail.PaxRefID[0]],
				Quantity:      paxQuantity,
				UnitBase:      unitBase,
				UnitTax:       unitTax,
				UnitTotal:     unitTotal,
				TotalAmount:   unitTotal * float64(paxQuantity),
			})
		}

		var journeys []domain.FlightJourney
		for _, journey := range offer.JourneyOverview.JourneyPriceClass {
			journeyOrder := journeyOrderMap[journey.PaxJourneyRefID]

			stops := 0
			var segments []domain.FlightSegment
			jou := paxJourney[journey.PaxJourneyRefID]
			for i, segment := range jou.PaxSegmentRefID {
				var layover time.Duration
				if i < len(jou.PaxSegmentRefID)-1 {
					arrival, err := time.Parse("2006-01-02T15:04:05", marketingSegments[paxSegment[jou.PaxSegmentRefID[i]]].Arrival.AircraftScheduledDateTime)
					if err != nil {
						fmt.Println(fmt.Errorf("arrival error: %w", err))
					}
					dep, err := time.Parse("2006-01-02T15:04:05", marketingSegments[paxSegment[jou.PaxSegmentRefID[i+1]]].Dep.AircraftScheduledDateTime)
					if err != nil {
						fmt.Println(fmt.Errorf("Depature error: %v", err))
					}
					layover = dep.Sub(arrival)
				}
				var flightSegmentLegs []domain.FlightLeg
				var aircraftType domain.AircraftType
				marketingSeg := marketingSegments[paxSegment[segment]]

				opSeg := operatingSegments[marketingSeg.DatedOperatingSegmentRefId]
				flightLegsIds := opSeg.DatedOperatingLegRefID

				if len(flightLegsIds) > 0 {
					aircraftType = domain.AircraftType{
						Name: operatingLegsList[flightLegsIds[0]].CarrierAircraftType.CarrierAircraftTypeName,
						Code: operatingLegsList[flightLegsIds[0]].CarrierAircraftType.CarrierAircraftTypeCode,
					}
				}

				if len(flightLegsIds) > 1 {
					for _, legId := range flightLegsIds {
						flightSegmentLegs = append(flightSegmentLegs, domain.FlightLeg{
							Origin:        operatingLegsList[legId].Dep.IATALocationCode,
							Destination:   operatingLegsList[legId].Arrival.IATALocationCode,
							DepartureTime: operatingLegsList[legId].Dep.AircraftScheduledDateTime,
							ArrivalTime:   operatingLegsList[legId].Arrival.AircraftScheduledDateTime,
							AircraftType: domain.AircraftType{
								Name: operatingLegsList[legId].CarrierAircraftType.CarrierAircraftTypeName,
								Code: operatingLegsList[legId].CarrierAircraftType.CarrierAircraftTypeCode,
							},
						})
					}
					if len(segments) > 0 {
						stops += len(flightSegmentLegs) - 1
					}
				}

				segments = append(segments, domain.FlightSegment{
					SegmentID:           segment,
					MarketingCarrier:    marketingSeg.CarrierDesigCode,
					OperatingCarrier:    opSeg.CarrierDesigCode,
					FlightNumber:        marketingSeg.MarketingCarrierFlightNumberText,
					Origin:              marketingSeg.Dep.IATALocationCode,
					OriginTerminal:      marketingSeg.Dep.TerminalName,
					Destination:         marketingSeg.Arrival.IATALocationCode,
					DestinationTerminal: marketingSeg.Arrival.TerminalName,
					DepartureTime:       marketingSeg.Dep.AircraftScheduledDateTime,
					ArrivalTime:         marketingSeg.Arrival.AircraftScheduledDateTime,
					Duration:            opSeg.Duration,
					AircraftType:        aircraftType,
					LayoverDuration:     formatISODuration(layover),
					Legs:                flightSegmentLegs,
					BookingClass:        rbdMap[segment],
					Baggage:             segmentBaggageMap[segment],
				})
			}
			stops += len(segments) - 1
			journeys = append(journeys, domain.FlightJourney{
				JourneyOrder:  journeyOrder,
				Duration:      jou.Duration,
				Stops:         stops,
				Cabin:         domain.CabinType(priceClass[journey.PriceClassRefID].CabinType.CabinTypeName),
				FareBrand:     priceClass[journey.PriceClassRefID].Name,
				FareBasisCode: priceClass[journey.PriceClassRefID].FareBasisCode,
				Segments:      segments,
			})
		}

		sort.Slice(journeys, func(i, j int) bool { return journeys[i].JourneyOrder < journeys[j].JourneyOrder })

		price := offer.OfferItem[0].Price

		totalPrice, err := strconv.ParseFloat(price.TotalAmount.Text, 64)
		if err != nil {
			log.Printf("totalPrice parse error (%s): %v", offer.OfferID, err)
		}

		baseFare, err := strconv.ParseFloat(price.EquivAmount.Text, 64)
		if err != nil {
			log.Printf("baseFare parse error (%s): %v", offer.OfferID, err)
		}

		taxPrice, err := strconv.ParseFloat(price.TaxSummary.TotalTaxAmount.Text, 64)
		if err != nil {
			log.Printf("taxPrice parse error (%s): %v", offer.OfferID, err)
		}

		currency := price.TotalAmount.CurCode
		if currency == "" {
			currency = price.EquivAmount.CurCode
		}

		flightOffer := domain.FlightOffer{
			OfferID:           offer.OfferID,
			Supplier:          "TK",
			ExpiresAt:         offer.OfferExpirationTimeLimitDateTime,
			TotalPrice:        totalPrice,
			BaseFare:          baseFare,
			TaxPrice:          taxPrice,
			Currency:          currency,
			ValidatingCarrier: offer.OwnerCode,
			Penalties:         offerPenalties,
			PriceBreakdown:    priceBreakdowns,
			Journeys:          journeys,
		}

		offers = append(offers, flightOffer)
	}
	return offers

}
