package tk

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type TKConfig struct {
	BaseUrl      string `env:"tk_base_url"`
	TokenUrl     string `env:"tk_token_url"`
	ClientId     string `env:"tk_client_id"`
	ClientSecret string `env:"tk_client_secret"`
}

type Client struct {
	config     TKConfig
	httpClient *http.Client
}

func NewClient(config TKConfig) *Client {
	return &Client{
		config:     config,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) GetAirlineProfile(correlationID, trxID string) (*IATAAirlineProfileRS, error) {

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
	return &res, nil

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
