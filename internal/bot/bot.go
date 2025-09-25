package bot

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gymbo_t/internal/services"
)

type Bot struct {
	api     *tgbotapi.BotAPI
	user    services.UserService
	workout services.WorkoutService
	weight  services.WeightService
	meal    services.MealService
}

func NewBot(api *tgbotapi.BotAPI, user services.UserService, workout services.WorkoutService,
	weight services.WeightService, meal services.MealService) *Bot {
	return &Bot{
		api:     api,
		user:    user,
		workout: workout,
		weight:  weight,
		meal:    meal,
	}
}

func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			switch {
			case update.Message.IsCommand():
				b.handleCommand(update.Message)
			case !update.Message.IsCommand():
				if !isInCaseValues(update.Message.Text) {
					if state, exists := userStates[update.Message.From.ID]; exists {
						b.handleMessageWithState(update.Message, state)
					}
				} else {
					b.handleMessage(update.Message) // обработка кнопок и текстов
				}
			}
		}

		if update.CallbackQuery != nil {
			b.handleCallbackQuery(update.CallbackQuery)
		}

		//log.Println("Bot stopped")
	}
}
