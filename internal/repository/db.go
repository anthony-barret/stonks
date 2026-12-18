package repository

import (
	"github.com/anthony-barret/stonks/internal/providers/alphavantage"
	"github.com/redis/go-redis/v9"
)

type DataBase struct {
	redisClient    *redis.Client
	stockAPIClient *alphavantage.Client
}

func NewDataBase(redisOptions redis.Options, stockAPIClient *alphavantage.Client) *DataBase {
	return &DataBase{
		redisClient:    redis.NewClient(&redisOptions),
		stockAPIClient: stockAPIClient,
	}
}
