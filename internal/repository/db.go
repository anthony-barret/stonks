package repository

import (
	"github.com/redis/go-redis/v9"
)

type DataBase struct {
	redisClient *redis.Client
}

func NewDataBase(redisOptions redis.Options) *DataBase {
	return &DataBase{
		redisClient: redis.NewClient(&redisOptions),
	}
}
