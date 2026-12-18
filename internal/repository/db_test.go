package repository

import (
	"testing"

	"github.com/anthony-barret/stonks/internal/providers/alphavantage"
	"github.com/redis/go-redis/v9"
)

func TestNewDataBase(t *testing.T) {
	addr := "localhost:6379"
	password := "password"
	apiKey := "test-api-key"
	stockAPIClient := alphavantage.NewClient(apiKey)
	db := NewDataBase(redis.Options{Addr: addr, Password: password}, stockAPIClient)
	if db.stockAPIClient != stockAPIClient {
		t.Error("stockAPIClient is incorrect")
	}
	if db.redisClient.Options().Addr != addr {
		t.Errorf("expected Addr to be %q, got %q", db.redisClient.Options().Addr, addr)
	}
	if db.redisClient.Options().Password != password {
		t.Errorf("expected Password to be %q, got %q", db.redisClient.Options().Password, password)
	}
}
