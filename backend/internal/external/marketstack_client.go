package external

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// MarketStackClient handles communication with MarketStack API
type MarketStackClient struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewMarketStackClient creates a new MarketStack API client
func NewMarketStackClient(apiKey string) *MarketStackClient {
	return &MarketStackClient{
		BaseURL: "http://api.marketstack.com/v1",
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// MarketStackStock represents stock data from MarketStack
type MarketStackStock struct {
	Symbol        string  `json:"symbol"`
	Name          string  `json:"name"`
	Exchange      string  `json:"exchange"`
	Open          float64 `json:"open"`
	High          float64 `json:"high"`
	Low           float64 `json:"low"`
	Close         float64 `json:"close"`
	Volume        float64 `json:"volume"`
	Date          string  `json:"date"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"change_percent"`
}

// MarketStackResponse represents the API response
type MarketStackResponse struct {
	Pagination struct {
		Limit  int `json:"limit"`
		Offset int `json:"offset"`
		Count  int `json:"count"`
		Total  int `json:"total"`
	} `json:"pagination"`
	Data []MarketStackStock `json:"data"`
}

// MarketStackTickerResponse represents ticker info response
type MarketStackTickerResponse struct {
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Exchange string `json:"stock_exchange"`
}

// CompanyProfile represents detailed company information
type CompanyProfile struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name"`
	Exchange struct {
		Name    string `json:"name"`
		Acronym string `json:"acronym"`
		MIC     string `json:"mic"`
		Country string `json:"country"`
		City    string `json:"city"`
		Website string `json:"website"`
	} `json:"stock_exchange"`
	Country     string  `json:"country"`
	Currency    string  `json:"currency"`
	MarketCap   float64 `json:"market_cap"`
	Sector      string  `json:"sector"`
	Industry    string  `json:"industry"`
	Website     string  `json:"website"`
	Description string  `json:"description"`
	CEO         string  `json:"ceo"`
	Employees   int     `json:"employees"`
	Founded     string  `json:"founded"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	State       string  `json:"state"`
	Zip         string  `json:"zip"`
	Phone       string  `json:"phone"`
}

// GetEODData fetches end-of-day stock data from MarketStack
func (c *MarketStackClient) GetEODData(symbols []string, limit int) ([]MarketStackStock, error) {
	endpoint := fmt.Sprintf("%s/eod/latest", c.BaseURL)

	params := url.Values{}
	params.Add("access_key", c.APIKey)
	if len(symbols) > 0 {
		symbolsStr := ""
		for i, sym := range symbols {
			if i > 0 {
				symbolsStr += ","
			}
			symbolsStr += sym
		}
		params.Add("symbols", symbolsStr)
	}
	if limit > 0 {
		params.Add("limit", fmt.Sprintf("%d", limit))
	}

	endpoint = fmt.Sprintf("%s?%s", endpoint, params.Encode())

	resp, err := c.HTTPClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch EOD data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("MarketStack API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result MarketStackResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Data, nil
}

// GetStockInfo fetches detailed information for a specific stock
func (c *MarketStackClient) GetStockInfo(symbol string) (*MarketStackStock, error) {
	endpoint := fmt.Sprintf("%s/eod/latest", c.BaseURL)

	params := url.Values{}
	params.Add("access_key", c.APIKey)
	params.Add("symbols", symbol)

	endpoint = fmt.Sprintf("%s?%s", endpoint, params.Encode())

	resp, err := c.HTTPClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch stock info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("MarketStack API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result MarketStackResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no data found for symbol: %s", symbol)
	}

	return &result.Data[0], nil
}

// GetStockHistory fetches historical price data
func (c *MarketStackClient) GetStockHistory(symbol string, fromDate, toDate time.Time) ([]MarketStackStock, error) {
	endpoint := fmt.Sprintf("%s/eod", c.BaseURL)

	params := url.Values{}
	params.Add("access_key", c.APIKey)
	params.Add("symbols", symbol)
	params.Add("date_from", fromDate.Format("2006-01-02"))
	params.Add("date_to", toDate.Format("2006-01-02"))
	params.Add("limit", "1000")

	endpoint = fmt.Sprintf("%s?%s", endpoint, params.Encode())

	resp, err := c.HTTPClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch stock history: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("MarketStack API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result MarketStackResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Data, nil
}

// GetCompanyProfile fetches detailed company profile information
func (c *MarketStackClient) GetCompanyProfile(symbol string) (*CompanyProfile, error) {
	endpoint := fmt.Sprintf("%s/tickers/%s", c.BaseURL, symbol)

	params := url.Values{}
	params.Add("access_key", c.APIKey)

	endpoint = fmt.Sprintf("%s?%s", endpoint, params.Encode())

	resp, err := c.HTTPClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch company profile: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("MarketStack API returned status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var profile CompanyProfile
	if err := json.Unmarshal(body, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &profile, nil
}
