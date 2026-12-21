package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/anthony-barret/stonks/internal/discord"
	"github.com/anthony-barret/stonks/internal/providers/alphavantage"
	"github.com/anthony-barret/stonks/internal/repository"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	avAPIKey := os.Getenv("ALPHAVANTAGE_TOKEN")
	stockAPI := alphavantage.NewClient(avAPIKey)
	dbNumber, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil {
		log.Fatal("REDIS_DB is not an integer")
	}
	redisOptions := redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       dbNumber,
	}
	db := repository.NewDataBase(redisOptions, stockAPI)
	discordClient, _ := discord.NewClient(os.Getenv("DISCORD_APP_ID"), os.Getenv("DISCORD_GUILD_ID"), os.Getenv("DISCORD_TOKEN"), db)
	discordClient.Run()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	discordClient.Stop()
}
