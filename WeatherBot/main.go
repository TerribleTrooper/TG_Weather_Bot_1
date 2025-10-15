package main

import (
	"WeatherBot/clients/openweather"
	"WeatherBot/handler"
	"WeatherBot/repo"
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	conn, erro := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if erro != nil {
		log.Fatalf("Unable to connect to database %v", erro)
	}
	defer conn.Close()

	err := conn.Ping(context.Background())
	if err != nil {
		log.Fatal("error ping db")
	}

	bot, err := tgbotapi.NewBotAPI(os.Getenv("BOT_TOKEN"))
	if err != nil {
		log.Panic(err)
	}

	owClien := openweather.New(os.Getenv("OPENWEATHERAPI_KEY"))
	userRep := repo.New(conn)
	botHandler := handler.New(bot, owClien, userRep)

	bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	botHandler.Start()
}
