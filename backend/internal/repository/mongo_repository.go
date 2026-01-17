package repository

import (
	"context"
	"errors"
	"stock-backend/internal/models"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoStockRepository implements StockRepository using MongoDB
type MongoStockRepository struct {
	db                  *mongo.Database
	stocksCollection    *mongo.Collection
	pricesCollection    *mongo.Collection
	companiesCollection *mongo.Collection
	sectorsCollection   *mongo.Collection
}

// NewMongoStockRepository creates a new MongoDB repository
func NewMongoStockRepository(db *mongo.Database) *MongoStockRepository {
	return &MongoStockRepository{
		db:                  db,
		stocksCollection:    db.Collection("stocks"),
		pricesCollection:    db.Collection("stock_prices"),
		companiesCollection: db.Collection("companies"),
		sectorsCollection:   db.Collection("sectors"),
	}
}

// SearchStocks searches for stocks by symbol or name
func (r *MongoStockRepository) SearchStocks(query string) ([]models.Stock, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"$or": []bson.M{
			{"symbol": bson.M{"$regex": query, "$options": "i"}},
			{"name": bson.M{"$regex": query, "$options": "i"}},
		},
		"status": "active",
	}

	cursor, err := r.stocksCollection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stocks []models.Stock
	if err = cursor.All(ctx, &stocks); err != nil {
		return nil, err
	}

	// Populate sector code for each stock
	if err = r.populateSectorCode(ctx, &stocks); err != nil {
		return nil, err
	}

	return stocks, nil
}

// GetStockBySymbol retrieves a stock by its symbol
func (r *MongoStockRepository) GetStockBySymbol(symbol string) (*models.Stock, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{
		"symbol": strings.ToUpper(symbol),
		"status": "active",
	}

	var stock models.Stock
	err := r.stocksCollection.FindOne(ctx, filter).Decode(&stock)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("stock not found")
		}
		return nil, err
	}

	// Populate sector code
	stocks := []models.Stock{stock}
	if err = r.populateSectorCode(ctx, &stocks); err != nil {
		return nil, err
	}
	stock = stocks[0]

	return &stock, nil
}

// GetStockHistory retrieves historical price data
func (r *MongoStockRepository) GetStockHistory(symbol string, from, to time.Time) (*models.StockHistory, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"symbol": strings.ToUpper(symbol),
		"date": bson.M{
			"$gte": from,
			"$lte": to,
		},
	}

	opts := options.Find().SetSort(bson.D{primitive.E{Key: "date", Value: 1}})
	cursor, err := r.pricesCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var dataPoints []models.StockDataPoint
	for cursor.Next(ctx) {
		var price bson.M
		if err := cursor.Decode(&price); err != nil {
			continue
		}

		// Helper function to convert to float64
		toFloat64 := func(v interface{}) float64 {
			switch val := v.(type) {
			case float64:
				return val
			case float32:
				return float64(val)
			case int:
				return float64(val)
			case int32:
				return float64(val)
			case int64:
				return float64(val)
			default:
				return 0
			}
		}

		// Helper function to convert to int64
		toInt64 := func(v interface{}) int64 {
			switch val := v.(type) {
			case int64:
				return val
			case int32:
				return int64(val)
			case int:
				return int64(val)
			case float64:
				return int64(val)
			default:
				return 0
			}
		}

		dateTime, ok := price["date"].(primitive.DateTime)
		if !ok {
			continue
		}

		dataPoints = append(dataPoints, models.StockDataPoint{
			Date:   dateTime.Time().Format("2006-01-02"),
			Open:   toFloat64(price["open"]),
			High:   toFloat64(price["high"]),
			Low:    toFloat64(price["low"]),
			Close:  toFloat64(price["close"]),
			Volume: toInt64(price["volume"]),
		})
	}

	return &models.StockHistory{
		Symbol: symbol,
		Data:   dataPoints,
	}, nil
}

// GetSectors retrieves all sectors
func (r *MongoStockRepository) GetSectors() ([]models.Sector, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"status": "active"}
	cursor, err := r.sectorsCollection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var sectors []models.Sector
	if err = cursor.All(ctx, &sectors); err != nil {
		return nil, err
	}

	return sectors, nil
}

// GetStocksBySector retrieves stocks in a specific sector
func (r *MongoStockRepository) GetStocksBySector(sectorCode string) ([]models.Stock, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// First, get the sector ID
	var sector bson.M
	err := r.sectorsCollection.FindOne(ctx, bson.M{"code": sectorCode}).Decode(&sector)
	if err != nil {
		return nil, err
	}

	sectorID := sector["_id"].(primitive.ObjectID)

	// Then get stocks with this sector ID
	filter := bson.M{
		"sectorId": sectorID,
		"status":   "active",
	}

	cursor, err := r.stocksCollection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var stocks []models.Stock
	if err = cursor.All(ctx, &stocks); err != nil {
		return nil, err
	}

	// Populate sector code
	if err = r.populateSectorCode(ctx, &stocks); err != nil {
		return nil, err
	}

	return stocks, nil
}

// populateSectorCode populates the Sector field with sector code from sectorId
func (r *MongoStockRepository) populateSectorCode(ctx context.Context, stocks *[]models.Stock) error {
	// Get all sectors for mapping
	var sectors []models.Sector
	cursor, err := r.sectorsCollection.Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &sectors); err != nil {
		return err
	}

	// Create a map of sector ID to sector code
	sectorMap := make(map[primitive.ObjectID]string)
	for _, sector := range sectors {
		sectorMap[sector.ID] = sector.Code
	}

	// Populate sector code for each stock
	for i := range *stocks {
		if sectorCode, ok := sectorMap[(*stocks)[i].SectorID]; ok {
			(*stocks)[i].Sector = sectorCode
		}
	}

	return nil
}

// SaveStock inserts or updates a stock document
func (r *MongoStockRepository) SaveStock(stock *models.Stock) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"symbol": stock.Symbol}
	update := bson.M{
		"$set": stock,
		"$currentDate": bson.M{
			"updatedAt": true,
		},
	}

	opts := options.Update().SetUpsert(true)
	_, err := r.stocksCollection.UpdateOne(ctx, filter, update, opts)
	return err
}

// SaveStockPrice inserts a new stock price record
func (r *MongoStockRepository) SaveStockPrice(price interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.pricesCollection.InsertOne(ctx, price)
	return err
}

// GetCompanyInfo retrieves detailed company information
func (r *MongoStockRepository) GetCompanyInfo(symbol string) (interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{
		"symbol": strings.ToUpper(symbol),
		"status": "active",
	}

	var company bson.M
	err := r.companiesCollection.FindOne(ctx, filter).Decode(&company)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("company not found")
		}
		return nil, err
	}

	return company, nil
}

// CreateIndexes creates necessary indexes for optimal performance
func (r *MongoStockRepository) CreateIndexes() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stocks indexes
	stockIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{primitive.E{Key: "symbol", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{primitive.E{Key: "exchange", Value: 1}, primitive.E{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{primitive.E{Key: "sectorId", Value: 1}},
		},
		{
			Keys: bson.D{primitive.E{Key: "marketCap", Value: -1}},
		},
	}
	_, err := r.stocksCollection.Indexes().CreateMany(ctx, stockIndexes)
	if err != nil {
		return err
	}

	// Stock prices indexes
	priceIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{primitive.E{Key: "symbol", Value: 1}, primitive.E{Key: "date", Value: -1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{primitive.E{Key: "date", Value: -1}},
		},
	}
	_, err = r.pricesCollection.Indexes().CreateMany(ctx, priceIndexes)
	if err != nil {
		return err
	}

	// Sectors indexes
	sectorIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "code", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}
	_, err = r.sectorsCollection.Indexes().CreateMany(ctx, sectorIndexes)
	if err != nil {
		return err
	}

	// Companies indexes
	companyIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "symbol", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
	}
	_, err = r.companiesCollection.Indexes().CreateMany(ctx, companyIndexes)

	return err
}
