package tk

type DataLists struct {
	BaggageAllowanceList      []BaggageAllowance      `xml:"BaggageAllowanceList>BaggageAllowance"`
	DatedMarketingSegmentList []DatedMarketingSegment `xml:"DatedMarketingSegmentList>DatedMarketingSegment"`
	DatedOperatingLegList     []DatedOperatingLeg     `xml:"DatedOperatingLegList>DatedOperatingLeg"`
	DatedOperatingSegmentList []DatedOperatingSegment `xml:"DatedOperatingSegmentList>DatedOperatingSegment"`
	OriginDestList            []OriginDest            `xml:"OriginDestList>OriginDest"`
	PaxJourneyList            []PaxJourney            `xml:"PaxJourneyList>PaxJourney"`
	PaxList                   []Pax                   `xml:"PaxList>Pax"`
	PaxSegmentList            []PaxSegment            `xml:"PaxSegmentList>PaxSegment"`
	PenaltyList               []Penalty               `xml:"PenaltyList>Penalty"`
	PriceClassList            []PriceClass            `xml:"PriceClassList>PriceClass"`
	ServiceDefinitionList     []ServiceDefinition     `xml:"ServiceDefinitionList>ServiceDefinition"`
}

type BaggageAllowance struct {
	ApplicablePartyText string `xml:"ApplicablePartyText"`
	BaggageAllowanceID  string `xml:"BaggageAllowanceID"`
	PieceAllowance      struct {
		TotalQty string `xml:"TotalQty"`
	} `xml:"PieceAllowance"`
	TypeCode        string `xml:"TypeCode"`
	WeightAllowance struct {
		MaximumWeightMeasure      string `xml:"MaximumWeightMeasure"`
		TotalMaximumWeightMeasure string `xml:"TotalMaximumWeightMeasure"`
		WeightUnitOfMeasurement   string `xml:"WeightUnitOfMeasurement"`
	} `xml:"WeightAllowance"`
}

type DatedMarketingSegment struct {
	Arrival struct {
		AircraftScheduledDateTime string `xml:"AircraftScheduledDateTime"`
		IATALocationCode          string `xml:"IATA_LocationCode"`
		StationName               string `xml:"StationName"`
		TerminalName              string `xml:"TerminalName"`
	} `xml:"Arrival"`
	CarrierDesigCode           string `xml:"CarrierDesigCode"`
	CarrierName                string `xml:"CarrierName"`
	DatedMarketingSegmentId    string `xml:"DatedMarketingSegmentId"`
	DatedOperatingSegmentRefId string `xml:"DatedOperatingSegmentRefId"`
	Dep                        struct {
		AircraftScheduledDateTime string `xml:"AircraftScheduledDateTime"`
		IATALocationCode          string `xml:"IATA_LocationCode"`
		StationName               string `xml:"StationName"`
		TerminalName              string `xml:"TerminalName"`
	} `xml:"Dep"`
	MarketingCarrierFlightNumberText string `xml:"MarketingCarrierFlightNumberText"`
}

type DatedOperatingLeg struct {
	Arrival struct {
		AircraftScheduledDateTime string `xml:"AircraftScheduledDateTime"`
		IATALocationCode          string `xml:"IATA_LocationCode"`
		StationName               string `xml:"StationName"`
		TerminalName              string `xml:"TerminalName"`
	} `xml:"Arrival"`
	CarrierAircraftType struct {
		CarrierAircraftTypeCode string `xml:"CarrierAircraftTypeCode"`
		CarrierAircraftTypeName string `xml:"CarrierAircraftTypeName"`
	} `xml:"CarrierAircraftType"`
	DatedOperatingLegID string `xml:"DatedOperatingLegID"`
	Dep                 struct {
		AircraftScheduledDateTime string `xml:"AircraftScheduledDateTime"`
		IATALocationCode          string `xml:"IATA_LocationCode"`
		StationName               string `xml:"StationName"`
		TerminalName              string `xml:"TerminalName"`
	} `xml:"Dep"`
	IATAAircraftType struct {
		IATAAircraftTypeCode string `xml:"IATA_AircraftTypeCode"`
	} `xml:"IATA_AircraftType"`
}

type DatedOperatingSegment struct {
	CarrierDesigCode                 string   `xml:"CarrierDesigCode"`
	CarrierName                      string   `xml:"CarrierName"`
	DatedOperatingLegRefID           []string `xml:"DatedOperatingLegRefID"`
	DatedOperatingSegmentId          string   `xml:"DatedOperatingSegmentId"`
	Duration                         string   `xml:"Duration"`
	OperatingCarrierFlightNumberText string   `xml:"OperatingCarrierFlightNumberText"`
}

type OriginDest struct {
	DestCode        string   `xml:"DestCode"`
	OriginCode      string   `xml:"OriginCode"`
	OriginDestID    string   `xml:"OriginDestID"`
	PaxJourneyRefID []string `xml:"PaxJourneyRefID"`
}

type PaxJourney struct {
	Duration        string   `xml:"Duration"`
	PaxJourneyID    string   `xml:"PaxJourneyID"`
	PaxSegmentRefID []string `xml:"PaxSegmentRefID"`
}

type Pax struct {
	PaxID string `xml:"PaxID"`
	PTC   string `xml:"PTC"`
}

type PaxSegment struct {
	DatedMarketingSegmentRefId string `xml:"DatedMarketingSegmentRefId"`
	MarketingCarrierRBDCode    string `xml:"MarketingCarrierRBD_Code"`
	PaxSegmentID               string `xml:"PaxSegmentID"`
}

type Penalty struct {
	DescText  string `xml:"DescText"`
	PenaltyID string `xml:"PenaltyID"`
	Price     struct {
		TotalAmount struct {
			Text    string `xml:",chardata"`
			CurCode string `xml:"CurCode,attr"`
		} `xml:"TotalAmount"`
	} `xml:"Price"`
	TypeCode string `xml:"TypeCode"`
}

type PriceClass struct {
	CabinType struct {
		CabinTypeCode string `xml:"CabinTypeCode"`
		CabinTypeName string `xml:"CabinTypeName"`
	} `xml:"CabinType"`
	Code          string `xml:"Code"`
	FareBasisCode string `xml:"FareBasisCode"`
	Name          string `xml:"Name"`
	PriceClassID  string `xml:"PriceClassID"`
}

type ServiceDefinition struct {
	Desc struct {
		DescText string `xml:"DescText"`
	} `xml:"Desc"`
	Name                string `xml:"Name"`
	OwnerCode           string `xml:"OwnerCode"`
	RFISC               string `xml:"RFISC"`
	ServiceDefinitionID string `xml:"ServiceDefinitionID"`
}
