package tk

type FlightOffer struct {
	OfferID    string
	TotalPrice string
	Currency   string
	Expiration string
	Journeys   []FlightJourney
	offerItem  string
}

type FlightJourney struct {
	Duration  string
	CabinName string
	FareBrand string
	Segments  []FlightSegment
}
type FlightSegment struct {
	CarrierCode   string
	FlightNumber  string
	Origin        string
	Destination   string
	DepartureTime string
	ArrivalTime   string
}

func mapAirShoppingRS(rs *IATAAirShoppingRS) []FlightOffer {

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

	var offers []FlightOffer

	for _, offer := range rs.Response.OffersGroup.CarrierOffers.Offer {
		if len(offer.OfferItem) == 0 {
			continue
		}

		var journeys []FlightJourney

		for _, journey := range offer.JourneyOverview.JourneyPriceClass {

			var segments []FlightSegment

			jou := paxJourney[journey.PaxJourneyRefID]

			// for _, segment := range jou.PaxSegmentRefID {
			// 	segments = append(segments, FlightSegment{
			// 		CarrierCode:   marketingSegments[paxSegment[segment]].CarrierDesigCode,
			// 		FlightNumber:  marketingSegments[paxSegment[segment]].MarketingCarrierFlightNumberText,
			// 		Origin:        marketingSegments[paxSegment[segment]].Dep.IATALocationCode,
			// 		Destination:   marketingSegments[paxSegment[segment]].Arrival.IATALocationCode,
			// 		DepartureTime: marketingSegments[paxSegment[segment]].Dep.AircraftScheduledDateTime,
			// 		ArrivalTime:   marketingSegments[paxSegment[segment]].Arrival.AircraftScheduledDateTime,
			// 	})
			// }

			for _, segment := range jou.PaxSegmentRefID {
				seg := marketingSegments[paxSegment[segment]]
				segments = append(segments, FlightSegment{
					CarrierCode:   seg.CarrierDesigCode,
					FlightNumber:  seg.MarketingCarrierFlightNumberText,
					Origin:        seg.Dep.IATALocationCode,
					Destination:   seg.Arrival.IATALocationCode,
					DepartureTime: seg.Dep.AircraftScheduledDateTime,
					ArrivalTime:   seg.Arrival.AircraftScheduledDateTime,
				})
			}

			journeys = append(journeys, FlightJourney{
				Duration:  jou.Duration,
				CabinName: priceClass[journey.PriceClassRefID].CabinType.CabinTypeName,
				FareBrand: priceClass[journey.PriceClassRefID].Name,
				Segments:  segments,
			})
		}

		flightOffer := FlightOffer{
			OfferID:    offer.OfferID,
			TotalPrice: offer.OfferItem[0].Price.TotalAmount.Text,
			Currency:   offer.OfferItem[0].Price.EquivAmount.CurCode,
			Expiration: offer.OfferExpirationTimeLimitDateTime,
			Journeys:   journeys,
			offerItem:  offer.OfferItem[0].OfferItemID,
		}
		offers = append(offers, flightOffer)
	}
	return offers

}
