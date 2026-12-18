package tk

import (
	"fmt"
	"tk-api-first-glance/internal/domain"
)

func mapOfferPriceRS(rs *IATAOfferPriceRS) domain.OfferPrice {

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

	paymentMethods := make(map[string]bool, len(rs.Response.PaymentFunctions))
	for _, paymentFunction := range rs.Response.PaymentFunctions {
		for _, pm := range paymentFunction.PaymentSupportedMethod {
			paymentMethods[pm.PaymentTypeCode] = pm.PaymentRedirectionInd == "true"

		}
	}

	fmt.Println(paymentMethods)

	return domain.OfferPrice{}

}
