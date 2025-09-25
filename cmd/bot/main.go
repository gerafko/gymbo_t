package main

import (
	"context"
	"log"
	"os"

	"gymbo_t/internal/bot"
	repository "gymbo_t/internal/db"
	"gymbo_t/internal/services"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	defer pool.Close()

	repo := repository.NewRepository(pool)

	// сервисы
	userService := services.NewUserService(repo)
	workoutService := services.NewWorkoutService(repo)
	weightService := services.NewWeightService(repo)
	mealService := services.NewMealService(repo)

	// подключаемся к Telegram API
	token := os.Getenv("TELEGRAM_TOKEN")

	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("Ошибка запуска бота: %v", err)
	}

	// создаём бота
	b := bot.NewBot(api, userService, workoutService, weightService, mealService)

	log.Println("Бот запущен...")

	b.Start()
}
