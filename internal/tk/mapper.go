package tk

import (
	"fmt"
	"tk-api-first-glance/internal/domain"
)

var cabinTypeCodes = map[domain.CabinType]string{
	domain.First:           "1",
	domain.Business:        "2",
	domain.Economy:         "3",
	domain.EconomyPremium:  "4",
	domain.BusinessPremium: "2", // or TK's exact code if different
	domain.FirstPremium:    "1",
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

	//1-marketing segments
	marketingSegments := make(map[string]DatedMarketingSegment)
	for _, seg := range rs.Response.DataLists.DatedMarketingSegmentList.DatedMarketingSegment {
		marketingSegments[seg.DatedMarketingSegmentId] = seg
	}

	//2- Pax Journey
	paxJourney := make(map[string]PaxJourney)
	for _, journey := range rs.Response.DataLists.PaxJourneyList.PaxJourney {
		paxJourney[journey.PaxJourneyID] = journey
	}

	//3- Price Class
	priceClass := make(map[string]PriceClass)
	for _, price := range rs.Response.DataLists.PriceClassList.PriceClass {
		priceClass[price.PriceClassID] = price
	}
	paxSegment := make(map[string]string)
	for _, segment := range rs.Response.DataLists.PaxSegmentList.PaxSegment {
		paxSegment[segment.PaxSegmentID] = segment.DatedMarketingSegmentRefId
	}

	var offers []domain.FlightOffer

	for _, offer := range rs.Response.OffersGroup.CarrierOffers.Offer {
		if len(offer.OfferItem) == 0 {
			continue
		}

		var journeys []domain.FlightJourney

		for _, journey := range offer.JourneyOverview.JourneyPriceClass {

			var segments []domain.FlightSegment

			jou := paxJourney[journey.PaxJourneyRefID]

			for _, segment := range jou.PaxSegmentRefID {
				seg := marketingSegments[paxSegment[segment]]
				segments = append(segments, domain.FlightSegment{
					CarrierCode:   seg.CarrierDesigCode,
					FlightNumber:  seg.MarketingCarrierFlightNumberText,
					Origin:        seg.Dep.IATALocationCode,
					Destination:   seg.Arrival.IATALocationCode,
					DepartureTime: seg.Dep.AircraftScheduledDateTime,
					ArrivalTime:   seg.Arrival.AircraftScheduledDateTime,
				})
			}

			journeys = append(journeys, domain.FlightJourney{
				Duration:  jou.Duration,
				CabinName: priceClass[journey.PriceClassRefID].CabinType.CabinTypeName,
				FareBrand: priceClass[journey.PriceClassRefID].Name,
				Segments:  segments,
			})
		}

		flightOffer := domain.FlightOffer{
			OfferID:    offer.OfferID,
			TotalPrice: offer.OfferItem[0].Price.TotalAmount.Text,
			Currency:   offer.OfferItem[0].Price.EquivAmount.CurCode,
			Expiration: offer.OfferExpirationTimeLimitDateTime,
			Journeys:   journeys,
			OfferItem:  offer.OfferItem[0].OfferItemID,
		}
		offers = append(offers, flightOffer)
	}
	return offers

}
