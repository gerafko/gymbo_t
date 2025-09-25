package bot

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// // --- COMMANDS ---
func (b *Bot) handleCommand(msg *tgbotapi.Message) {
	switch msg.Command() {
	case "start":
		b.handleStart(msg)
	case "myworkouts":
		b.handleMyWorkouts(msg)
	case "clients":
		b.handleClients(msg)
	case "attach":
		b.handleAttach(msg)
	case "addworkout":
		//b.handleAddWorkout(msg)
	case "setrole":
		b.handleSetRole(msg)
	case "info":
		b.handleInfo(msg)
	case "addweight":
		b.handleAddWeight(msg)
	case "weights":
		b.handleWeights(msg)
	case "addmeal":
		//b.handleAddMealPlan(msg)
	case "meals":
		b.handleMealPlans(msg)
	default:
		ctx := context.Background()

		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Неизвестная команда ❓")

		user, err := b.user.GetByTelegramID(ctx, msg.Chat.ID)
		if err == nil {
			msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		}

		b.api.Send(msgOut)
	}
}
