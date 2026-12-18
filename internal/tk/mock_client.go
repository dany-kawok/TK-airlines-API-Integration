package tk

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"tk-api-first-glance/internal/domain"
)

type MockClient struct{ xmlPath string }

func NewMockClient(xmlPath string) *MockClient {
	return &MockClient{
		xmlPath: xmlPath,
	}
}

func (mc *MockClient) Search(ctx context.Context, req domain.SearchRequest) ([]domain.FlightOffer, error) {
	fmt.Println("mock search handle")
	file, err := os.ReadFile(mc.xmlPath)

	if err != nil {
		return nil, fmt.Errorf("mock error %v", err)
	}
	var res IATAAirShoppingRS
	xml.Unmarshal(file, &res)
	offers := mapAirShoppingRS(&res)

	return offers, nil
}
func (mc *MockClient) OfferPrice(ctx context.Context, req domain.OfferPriceRQ) (domain.OfferPrice, error) {

	fmt.Println("mock offerPrice handle")
	file, err := os.ReadFile(mc.xmlPath)

	if err != nil {
		return domain.OfferPrice{}, fmt.Errorf("mock error %v", err)
	}
	var res IATAOfferPriceRS
	xml.Unmarshal(file, &res)
	offerPrice := mapOfferPriceRS(&res)

	return offerPrice, nil
}
