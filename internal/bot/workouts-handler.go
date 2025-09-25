package bot

import (
	"context"
	"fmt"
	"strings"

	"gymbo_t/utils"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func getUserIdContext(msg *tgbotapi.Message) int64 {
	userId := msg.From.ID
	if id, exist := userClients[msg.From.ID]; exist {
		userId = id
	}

	return userId
}

// --- WORKOUTS ---
func (b *Bot) handleMyWorkouts(msg *tgbotapi.Message) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))

		return
	}

	workouts, err := b.workout.GetUserWorkouts(ctx, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении тренировок ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	if len(workouts) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет тренировок 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	text := "Твои тренировки:\n"

	for _, w := range workouts {
		text += fmt.Sprintf("- %s\n(%s)\n\n", w.Date.Format("02.01.2006"), w.Notes)
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = workoutMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleMyFutureWorkouts(msg *tgbotapi.Message) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))

		return
	}

	workouts, err := b.workout.GetFutureUserWorkouts(ctx, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении тренировок ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	if len(workouts) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет тренировок 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	text := "Твои тренировки:\n"

	for _, w := range workouts {
		text += fmt.Sprintf("- %s\n(%s)\n\n", w.Date.Format("02.01.2006"), w.Notes)
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = workoutMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleMyPeriodWorkouts(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))

		return
	}

	parts := strings.Split(msg.Text, " ")
	if len(parts) != 2 {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты что-то не так написал ❗"))

		return
	}

	dateStart, err := utils.StrToTime(parts[0])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Дата старта введена не верно ❗"))

		return
	}

	dateEnd, err := utils.StrToTime(parts[1])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Дата окончания введена не верно ❗"))

		return
	}

	workouts, err := b.workout.GetPeriodUserWorkouts(ctx, dateStart, dateEnd, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении тренировок ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	if len(workouts) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет тренировок 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	text := fmt.Sprintf("Твои тренировки:\nС %s - по %s\n\n", dateStart.Format("02.01.2006"), dateEnd.Format("02.01.2006"))
	for _, w := range workouts {
		text += fmt.Sprintf("- %s\n(%s)\n\n", w.Date.Format("02.01.2006"), w.Notes)
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = workoutMenu(msg.From.ID)
	b.api.Send(msgOut)
}

// --- ADD WORKOUT --- (без изменений)
func (b *Bot) handleAddWorkout(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))

		return
	}

	timeWorkout, err := utils.StrToTime(params["date"])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗"))

		return
	}

	_, err = b.workout.CreateWorkout(ctx, msg.From.ID, user.Id, timeWorkout, msg.Text)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.From.ID, "Не удалось создать тренировку ❗"))

		return
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Тренировка создана ✔️")
	msgOut.ReplyMarkup = workoutMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleMyTodayWorkouts(msg *tgbotapi.Message) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))

		return
	}

	workouts, err := b.workout.GetTodayUserWorkouts(ctx, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении тренировок ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)

		b.api.Send(msgOut)
		return
	}

	if len(workouts) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет тренировок 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	text := "Твои тренировки:\n"

	for _, w := range workouts {
		text += fmt.Sprintf("- %s\n(%s)\n\n", w.Date.Format("02.01.2006"), w.Notes)
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = workoutMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleUpdateMyWorkout(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	userId := getUserIdContext(msg)

	user, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))

		return
	}

	date, err := utils.StrToTime(params["date"])
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗"))

		return
	}

	_, err = b.workout.UpdateUserWorkout(ctx, userId, date, msg.Text)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при обновлении тренировки ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	text := fmt.Sprintf("- %s тренировка обновлена", date.Format("02.01.2006"))

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = workoutMenu(msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleDeleteMyWorkout(msg *tgbotapi.Message, params map[string]string) {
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

	err = b.workout.DeleteUserWorkout(ctx, userId, date)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при удалении тренировки ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	text := fmt.Sprintf("- %s тренировка удалена", date.Format("02.01.2006"))

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = workoutMenu(msg.From.ID)
	b.api.Send(msgOut)
}
