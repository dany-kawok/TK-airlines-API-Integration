package tk

import (
	"encoding/xml"
	"os"
	"testing"
)

func TestMapAirShoppingRS(t *testing.T) {
	// 1. Arrange: load and unmarshal the sample XML
	data, err := os.ReadFile("testdata/air_shopping_response.xml")
	if err != nil {
		t.Fatalf("failed to read testdata: %v", err)
	}

	var rs IATAAirShoppingRS
	if err := xml.Unmarshal(data, &rs); err != nil {
		t.Fatalf("failed to unmarshal XML: %v", err)
	}

	// 2. Act: run your mapper
	offers := mapAirShoppingRS(&rs)

	// 3. Assert: verify the mapped data
	if len(offers) == 0 {
		t.Fatal("expected at least 1 offer, got 0")
	}

	first := offers[0]

	if first.TotalPrice != "1315.17" {
		t.Errorf("expected TotalPrice 1315.17, got %s", first.TotalPrice)
	}
	if first.Currency != "JOD" {
		t.Errorf("expected Currency JOD, got %s", first.Currency)
	}
	if len(first.Journeys) != 2 {
		t.Fatalf("expected 2 journeys, got %d", len(first.Journeys))
	}
	if len(first.Journeys[0].Segments) != 2 {
		t.Fatalf("expected 2 outbound segments, got %d", len(first.Journeys[0].Segments))
	}

	seg := first.Journeys[0].Segments[0]
	if seg.Origin != "AMM" || seg.Destination != "IST" {
		t.Errorf("expected AMM->IST, got %s->%s", seg.Origin, seg.Destination)
	}
}
