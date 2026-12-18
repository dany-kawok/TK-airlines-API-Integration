package tk

import (
	"strconv"
	"time"
)

// --- Request envelope structs (cns: prefixed for marshaling) ---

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
	Timestamp     string `xml:"cns:Timestamp,omitempty"`
	PrimaryLangID string `xml:"cns:PrimaryLangID,omitempty"`
	VersionNumber string `xml:"cns:VersionNumber,omitempty"`
}

func defaultDistributionChain() DistributionChain {
	return DistributionChain{
		DistributionChainLinks: []DistributionChainLink{
			{
				Ordinal: 1,
				OrgRole: "Seller",
				ParticipatingOrg: &ParticipatingOrg{
					Name:  "SAMA AMMAN",
					OrgID: "284312325",
				},
				SalesAgent:  &SalesAgent{SalesAgentId: "WS"},
				SalesBranch: &SalesBranch{SalesBranchId: "6PO"},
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

// --- Response envelope structs (no cns: prefix for unmarshaling) ---

type ResponseDistributionChain struct {
	Ns0                   string                          `xml:"ns0,attr"`
	Ns3                   string                          `xml:"ns3,attr"`
	DistributionChainLink []ResponseDistributionChainLink `xml:"DistributionChainLink"`
}

type ResponseDistributionChainLink struct {
	Ordinal          string `xml:"Ordinal"`
	OrgRole          string `xml:"OrgRole"`
	ParticipatingOrg struct {
		Name  string `xml:"Name"`
		OrgID string `xml:"OrgID"`
	} `xml:"ParticipatingOrg"`
	SalesAgent struct {
		SalesAgentID string `xml:"SalesAgentID"`
	} `xml:"SalesAgent"`
	SalesBranch struct {
		SalesBranchID string `xml:"SalesBranchID"`
	} `xml:"SalesBranch"`
}

type ResponsePayloadAttributes struct {
	Ns0           string `xml:"ns0,attr"`
	Ns3           string `xml:"ns3,attr"`
	CorrelationID string `xml:"CorrelationID"`
	PrimaryLangID string `xml:"PrimaryLangID"`
	Timestamp     string `xml:"Timestamp"`
	TrxID         string `xml:"TrxID"`
	VersionNumber string `xml:"VersionNumber"`
}

type NDCError struct {
	Code       string `xml:"Code"`
	DescText   string `xml:"DescText"`
	StatusText string `xml:"StatusText"`
	TypeCode   string `xml:"TypeCode"`
}

// --- Shared helpers ---

func formatISODuration(d time.Duration) string {
	totalMinutes := int(d.Minutes())
	if totalMinutes <= 0 {
		return ""
	}

	hours := totalMinutes / 60
	mins := totalMinutes % 60

	formatted := "PT"
	if hours > 0 {
		formatted += strconv.Itoa(hours) + "H"
	}
	if mins > 0 {
		formatted += strconv.Itoa(mins) + "M"
	}

	return formatted
}
