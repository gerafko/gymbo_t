package bot

import (
	"context"
	"fmt"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"gymbo_t/utils"
)

// --- MEAL PLANS --- (без изменений)
func (b *Bot) handleAddMealPlan(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	date, err := utils.StrToTime(params["date"])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Дата введена не верно ❗"))
		return
	}

	_, err = b.meal.CreateMealPlan(ctx, userId, date, msg.Text)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Не удалось создать план питания ❗"))
		return
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, "План питания создан ✔️")
	msgOut.ReplyMarkup = mealMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleMealPlans(msg *tgbotapi.Message) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))
		return
	}

	meals, err := b.meal.GetMealPlansByUser(ctx, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении планов питания ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	if len(meals) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет планов питания 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	text := "Твои планы питания:\n"

	for _, m := range meals {
		text += fmt.Sprintf("- %s (%s)\n", m.Description, m.Date.Format("2006-01-02"))
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = mealMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleMyFutureMealPlans(msg *tgbotapi.Message) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))
		return
	}

	meals, err := b.meal.GetFutureUserMealPlans(ctx, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении планов питания ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	if len(meals) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет планов питания 📭")
		msgOut.ReplyMarkup = mealMenu(msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	text := "Твои планы питания:\n"

	for _, m := range meals {
		text += fmt.Sprintf("- %s (%s)\n", m.Date.Format("02.01.2006"), m.Description)
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = mealMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleMyPeriodMealPlans(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))
		return
	}

	parts := strings.Split(msg.Text, " ")
	if len(parts) != 2 {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Ты что-то не так написал ❗"))
		return
	}

	dateStart, err := utils.StrToTime(parts[0])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Дата старта введена не верно ❗"))
		return
	}

	dateEnd, err := utils.StrToTime(parts[1])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Дата окончания введена не верно ❗"))
		return
	}

	meals, err := b.meal.GetPeriodUserMealPlans(ctx, dateStart, dateEnd, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.From.ID, "Ошибка при получении планов питания ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	if len(meals) == 0 {
		msgOut := tgbotapi.NewMessage(msg.From.ID, "У тебя пока нет планов питания 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	text := fmt.Sprintf("Твои планы питания:\nС %s - по %s\n", dateStart.Format("02.01.2006"), dateEnd.Format("02.01.2006"))
	for _, m := range meals {
		text += fmt.Sprintf("- %s (%s)\n", m.Date.Format("02.01.2006"), m.Description)
	}

	msgOut := tgbotapi.NewMessage(msg.From.ID, text)
	msgOut.ReplyMarkup = mealMenu(msg.From.ID)

	b.api.Send(msgOut)
}

func (b *Bot) handleMyTodayMealPlans(msg *tgbotapi.Message) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))
		return
	}

	meals, err := b.meal.GetTodayUserMealPlans(ctx, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении планов питания ❗")
		msgOut.ReplyMarkup = mealMenu(msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	if len(meals) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет планов питания 📭")
		msgOut.ReplyMarkup = mealMenu(msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	text := "Твой план питания:\n"

	for _, m := range meals {
		text += fmt.Sprintf("- %s (%s)\n", m.Date.Format("02.01.2006"), m.Description)
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = mealMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleDeleteMealPlan(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))
		return
	}

	date, err := utils.StrToTime(msg.Text)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗"))
		return
	}

	err = b.meal.DeleteMealPlan(ctx, date, user.Id)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Не удалось elfkbnm план питания ❗"))
		return
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, "План питания удален 🍽")
	msgOut.ReplyMarkup = mealMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleUpdateMealPlan(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))
		return
	}

	date, err := utils.StrToTime(params["date"])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Дата введена не верно ❗"))
		return
	}

	_, err = b.meal.UpdateUserMealPlans(ctx, user.Id, date, msg.Text)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.From.ID, "Ошибка при обновлении плана питания ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		return
	}

	text := fmt.Sprintf("- %s план питания обновлён", date.Format("02.01.2006"))

	msgOut := tgbotapi.NewMessage(msg.From.ID, text)
	msgOut.ReplyMarkup = mealMenu(msg.From.ID)
	b.api.Send(msgOut)
}
