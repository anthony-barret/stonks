package discord

import (
	"testing"

	"github.com/anthony-barret/stonks/internal/providers/alphavantage"
	"github.com/anthony-barret/stonks/internal/repository"
	"github.com/redis/go-redis/v9"
)

func TestNewClient(t *testing.T) {
	applicationID := "appID"
	guildID := "guildID"
	token := "token"
	db := repository.NewDataBase(redis.Options{Addr: "localhost:1234", Password: "", DB: 0}, alphavantage.NewClient("test-api-key"))
	client, err := NewClient(applicationID, guildID, token, db)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if client.applicationID != applicationID {
		t.Errorf("expected applicationID %q, got %q", applicationID, client.applicationID)
	}
	if client.guildID != guildID {
		t.Errorf("expected guildID %q, got %q", guildID, client.guildID)
	}
	if client.session.Token != "Bot "+token {
		t.Errorf("expected session.Token %q, got %q", "Bot "+token, client.session.Token)
	}
	if _, ok := interface{}(client.db).(*repository.DataBase); !ok {
		t.Fatal("db has an incorrect type")
	}
}
