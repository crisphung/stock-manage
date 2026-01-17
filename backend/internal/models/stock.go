package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Stock represents a stock/security with full MongoDB schema
type Stock struct {
	ID             primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Symbol         string             `json:"symbol" bson:"symbol"`
	Name           string             `json:"name" bson:"name"`
	NameEn         string             `json:"nameEn,omitempty" bson:"nameEn,omitempty"`
	Exchange       string             `json:"exchange" bson:"exchange"` // HOSE, HNX, UPCOM
	SectorID       primitive.ObjectID `json:"sectorId,omitempty" bson:"sectorId,omitempty"`
	Sector         string             `json:"sector,omitempty" bson:"-"` // For frontend compatibility
	CurrentPrice   float64            `json:"currentPrice" bson:"currentPrice"`
	OpenPrice      float64            `json:"openPrice,omitempty" bson:"openPrice,omitempty"`
	HighPrice      float64            `json:"highPrice,omitempty" bson:"highPrice,omitempty"`
	LowPrice       float64            `json:"lowPrice,omitempty" bson:"lowPrice,omitempty"`
	ClosePrice     float64            `json:"closePrice,omitempty" bson:"closePrice,omitempty"`
	Change         float64            `json:"change" bson:"change"`
	ChangePercent  float64            `json:"changePercent" bson:"changePercent"`
	Volume         int64              `json:"volume" bson:"volume"`
	Value          float64            `json:"value,omitempty" bson:"value,omitempty"`
	TotalVolume    int64              `json:"totalVolume,omitempty" bson:"totalVolume,omitempty"`
	MarketCap      float64            `json:"marketCap" bson:"marketCap"`
	EPS            float64            `json:"eps,omitempty" bson:"eps,omitempty"`
	PE             float64            `json:"pe,omitempty" bson:"pe,omitempty"`
	PB             float64            `json:"pb,omitempty" bson:"pb,omitempty"`
	ROE            float64            `json:"roe,omitempty" bson:"roe,omitempty"`
	ReferencePrice float64            `json:"referencePrice,omitempty" bson:"referencePrice,omitempty"`
	CeilingPrice   float64            `json:"ceilingPrice,omitempty" bson:"ceilingPrice,omitempty"`
	FloorPrice     float64            `json:"floorPrice,omitempty" bson:"floorPrice,omitempty"`
	Status         string             `json:"status" bson:"status"`
	TradingDate    time.Time          `json:"tradingDate,omitempty" bson:"tradingDate,omitempty"`
	LastUpdate     time.Time          `json:"lastUpdate,omitempty" bson:"lastUpdate,omitempty"`
	CreatedAt      time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time          `json:"updatedAt" bson:"updatedAt"`
}

// StockHistory represents historical price data
type StockHistory struct {
	Symbol string           `json:"symbol"`
	Data   []StockDataPoint `json:"data"`
}

// StockDataPoint represents a single data point in time
type StockDataPoint struct {
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
}

// Sector represents a business sector with full MongoDB schema
type Sector struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Code        string             `json:"code" bson:"code"`
	Name        string             `json:"name" bson:"name"`
	NameEn      string             `json:"nameEn,omitempty" bson:"nameEn,omitempty"`
	Description string             `json:"description,omitempty" bson:"description,omitempty"`
	Level       int                `json:"level,omitempty" bson:"level,omitempty"`
	Icon        string             `json:"icon,omitempty" bson:"icon,omitempty"`
	Color       string             `json:"color,omitempty" bson:"color,omitempty"`
	Status      string             `json:"status" bson:"status"`
	CreatedAt   time.Time          `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt" bson:"updatedAt"`
}

// SearchResult represents search results
type SearchResult struct {
	Stocks []Stock `json:"stocks"`
	Total  int     `json:"total"`
}
