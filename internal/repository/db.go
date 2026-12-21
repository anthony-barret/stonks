package repository

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/anthony-barret/stonks/internal/providers/alphavantage"
	"github.com/redis/go-redis/v9"
)

type DataBase struct {
	redisClient    *redis.Client
	stockAPIClient *alphavantage.Client
}

func NewDataBase(redisOptions redis.Options, stockAPIClient *alphavantage.Client) *DataBase {
	redisClient := redis.NewClient(&redisOptions)
	log.Println("Redis", redisClient.Ping(context.Background()))
	return &DataBase{
		redisClient:    redisClient,
		stockAPIClient: stockAPIClient,
	}
}

func (db *DataBase) GetMarketStatus() (*alphavantage.MarketStatus, error) {
	redisMarketStatus, err := db.redisClient.Get(context.Background(), "market_status").Result()
	if err != redis.Nil {
		// Use the cached version
		var ms alphavantage.MarketStatus
		json.Unmarshal([]byte(redisMarketStatus), &ms)
		return &ms, nil
	}
	marketStatus, err := db.stockAPIClient.GetMarketStatus()
	if err != nil {
		return nil, err
	}
	db.redisClient.Set(context.Background(), "market_status", marketStatus, time.Hour)
	return marketStatus, nil
}

func (db *DataBase) GetTimeSeriesDailyForSymbol(symbol string, limit int) (*alphavantage.TimeSeries, error) {
	redisTimeSeries, err := db.redisClient.Get(context.Background(), "timeseriesdaily:"+symbol).Result()
	if err != redis.Nil {
		// Use the cached version
		var ts alphavantage.TimeSeries
		json.Unmarshal([]byte(redisTimeSeries), &ts)
		return &ts, nil
	}
	timeSeries, err := db.stockAPIClient.GetTimeSeriesDailyForSymbol(symbol)
	if err != nil {
		return nil, err
	}
	db.redisClient.Set(context.Background(), "timeseriesdaily:"+symbol, timeSeries, 6*time.Hour)
	return timeSeries, nil
}

func (db *DataBase) TyckerSearch(symbol string) (*alphavantage.BestMatches, error) {
	redisBestMatches, err := db.redisClient.Get(context.Background(), "search:"+symbol).Result()
	if err != redis.Nil {
		// Use the cached version
		var bm alphavantage.BestMatches
		json.Unmarshal([]byte(redisBestMatches), &bm)
		return &bm, nil
	}
	bestMatches, err := db.stockAPIClient.TyckerSearch(symbol)
	if err != nil {
		return nil, err
	}
	db.redisClient.Set(context.Background(), "search:"+symbol, bestMatches, time.Hour)
	return bestMatches, nil
}
