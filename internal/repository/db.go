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
