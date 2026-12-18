package tk

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"tk-api-first-glance/internal/domain"

	"github.com/google/uuid"
)

type TKConfig struct {
	BaseUrl       string `env:"tk_base_url"`
	TokenUrl      string `env:"tk_token_url"`
	ClientId      string `env:"tk_client_id"`
	ClientSecret  string `env:"tk_client_secret"`
	CorrelationID string `env:"tk_correlationID"`
}

type Client struct {
	config        TKConfig
	httpClient    *http.Client
	CorrelationID string
}

func NewClient(config TKConfig) *Client {
	return &Client{
		config:        config,
		httpClient:    &http.Client{Timeout: 30 * time.Second},
		CorrelationID: config.CorrelationID,
	}
}

type RouteKey struct {
	Origin      string
	Destination string
}

type RouteMap map[RouteKey]bool

func (r RouteMap) IsValid(origin, destination string) bool {

	return r[RouteKey{Origin: origin, Destination: destination}]
}

func (c *Client) AirShopping(ctx context.Context, correlationID, trxID string, request ShoppingRequest) ([]domain.FlightOffer, error) {

	reqPayload := NewAirlineShoppingRQ(correlationID, trxID, request)
	xmlBytes, err := xml.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.config.BaseUrl+"/shop", bytes.NewBuffer(xmlBytes))

	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	token, err := c.getToken()
	if err != nil {
		return nil, fmt.Errorf("token problem: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/xml")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %s: %s", resp.Status, string(body))
	}

	var res IATAAirShoppingRS
	if err := xml.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if len(res.Error) > 0 {
		return nil, fmt.Errorf("TK API error [%s]: %s", res.Error[0].Code, res.Error[0].DescText)
	}

	offers := mapAirShoppingRS(&res)

	return offers, nil

}

func (c *Client) GetAirlineProfile(correlationID, trxID string) (*RouteMap, error) {

	reqPayload := NewAirlineProfileRQ(correlationID, trxID, "TK")
	xmlBytes, err := xml.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPost, c.config.BaseUrl+"/airline-profile", bytes.NewBuffer(xmlBytes))

	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	token, err := c.getToken()
	if err != nil {
		return nil, fmt.Errorf("token problem: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/xml")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %s: %s", resp.Status, string(body))
	}

	var res IATAAirlineProfileRS
	if err := xml.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	if len(res.Error) > 0 {
		return nil, fmt.Errorf("TK API error [%s]: %s", res.Error[0].Code, res.Error[0].DescText)
	}

	criteria := res.Response.AirlineProfile.AirlineProfileDataItem.OfferFilterCriteria
	routesDirectionalMap := make(RouteMap, len(criteria))
	for _, route := range criteria {

		od := route.OfferFilterCriteriaChoice.OfferFilterCriteriawithOriginandDest
		origin := od.OfferOriginPoint.IATALocationCode
		destination := od.OfferDestPoint.IATALocationCode
		dir := od.DirectionalIndText

		if dir == "1" || dir == "3" {
			routesDirectionalMap[RouteKey{Origin: origin, Destination: destination}] = true
			routesDirectionalMap[RouteKey{Origin: destination, Destination: origin}] = true
		}

		if dir == "2" || dir == "3" {
			routesDirectionalMap[RouteKey{Origin: origin, Destination: destination}] = true
			routesDirectionalMap[RouteKey{Origin: destination, Destination: origin}] = true
		}

	}
	return &routesDirectionalMap, nil

}

func (c *Client) getToken() (string, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	// form.Set("client_id", c.config.ClientId)
	// form.Set("client_secret", c.config.ClientSecret)

	req, err := http.NewRequest(http.MethodPost, c.config.TokenUrl, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	req.SetBasicAuth(c.config.ClientId, c.config.ClientSecret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("send token request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token status %s: %s", resp.Status, string(body))
	}

	var result struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode token: %w", err)
	}

	return result.AccessToken, nil
}

func (c *Client) Search(ctx context.Context, req domain.SearchRequest) ([]domain.FlightOffer, error) {

	request, err := mapAirShoppingRQ(req)
	if err != nil {
		return nil, fmt.Errorf("map request: %w", err)
	}

	trxID := uuid.NewString()
	offers, err := c.AirShopping(ctx, c.CorrelationID, trxID, request)
	if err != nil {
		return nil, fmt.Errorf("AirShopping error: %w", err)
	}
	return offers, nil
}

func (c *Client) OfferPrice(ctx context.Context, req OfferPriceRQ) (domain.OfferPrice, error) {
	return domain.OfferPrice{}, nil
}
