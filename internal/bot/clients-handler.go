package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"gymbo_t/internal/db"
)

// --- CLIENTS ---
func (b *Bot) handleClients(msg *tgbotapi.Message) {
	ctx := context.Background()

	user, err := b.user.GetByTelegramID(ctx, msg.From.ID)
	if err != nil || *user.Role != Trainer {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты не тренер ❗"))
		return
	}

	clients, err := b.user.GetClients(ctx, user.Id)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ошибка получения списка клиентов ❗"))

		return
	}

	if len(clients) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет клиентов 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	text := "Твои клиенты:\n"

	for _, c := range clients {
		text += fmt.Sprintf("- %s (@%s)\n", c.Name, c.Username)
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
	b.api.Send(msgOut)
}

func (b *Bot) handleClientsList(msg *tgbotapi.Message) {
	ctx := context.Background()

	user, err := b.user.GetByTelegramID(ctx, msg.From.ID)
	if err != nil || *user.Role != Trainer {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты не тренер ❗"))

		return
	}

	clients, err := b.user.GetClients(ctx, user.Id)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ошибка получения списка клиентов ❗"))

		return
	}

	if len(clients) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет клиентов 📭")
		b.api.Send(msgOut)

		return
	}

	keyboard := tgbotapi.NewInlineKeyboardMarkup()

	for _, c := range clients {
		buttonText := fmt.Sprintf("%s (@%s)", c.Name, c.Username)
		button := tgbotapi.NewInlineKeyboardButtonData(buttonText, fmt.Sprintf("in_client:%d", c.Id))
		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, []tgbotapi.InlineKeyboardButton{button})
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Твои клиенты:")
	msgOut.ReplyMarkup = keyboard

	b.api.Send(msgOut)
}

func (b *Bot) handleClientMenu(callback *tgbotapi.CallbackQuery) {
	ctx := context.Background()

	userIdStr := strings.TrimPrefix(callback.Data, "in_client:")

	userId, err := strconv.ParseInt(userIdStr, 10, 64)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Ошибка входа в меню управления клиентом ❗"))

		return
	}

	client, err := b.user.GetByTelegramID(ctx, userId)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Ошибка входа в меню управления клиентом ❗"))

		return
	}

	trainer, err := b.user.GetByTelegramID(ctx, callback.From.ID)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Ошибка входа в меню управления клиентом ❗"))

		return
	}

	clients, err := b.user.GetClients(ctx, trainer.Id)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Ошибка входа в меню управления клиентом ❗"))

		return
	}

	if !checkClientExist(clients, client) {
		b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Это не твой клиент, не шали ❗"))

		return
	}

	userClients[callback.From.ID] = client.Id

	edit := tgbotapi.NewEditMessageReplyMarkup(callback.Message.Chat.ID, callback.Message.MessageID, tgbotapi.InlineKeyboardMarkup{})
	b.api.Send(edit)

	msgOut := tgbotapi.NewMessage(callback.Message.Chat.ID, "Выбери действие:")
	msgOut.ReplyMarkup = InClientMainMenu()
	b.api.Send(msgOut)
}

func checkClientExist(clients []db.User, client *db.User) bool {
	for _, c := range clients {
		if c.Id == client.Id {
			return true
		}
	}

	return false
}

// --- ATTACH CLIENT ---
func (b *Bot) handleAttach(msg *tgbotapi.Message) {
	ctx := context.Background()

	trainer, err := b.user.GetByTelegramID(ctx, msg.From.ID)
	if err != nil || *trainer.Role != Trainer {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты не тренер ❗"))

		return
	}

	userStates[msg.From.ID] = map[string]string{"state": AwaitingClientAccountAdd}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Напишите имя клиента как @example. Я не могу добавить клиента с которым я не знаком 🖇")
	b.api.Send(msgOut)
}

func (b *Bot) handleAttachInvite(msg *tgbotapi.Message) {
	ctx := context.Background()

	trainer, err := b.user.GetByTelegramID(ctx, msg.From.ID)
	if err != nil || *trainer.Role != Trainer {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты не тренер ❗"))

		return
	}

	username := strings.ReplaceAll(msg.Text, "@", "")

	client, err := b.user.GetByUsername(ctx, username)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("Клиент @%s не найден 🦴", username)))

		return
	}

	confirmMsg := tgbotapi.NewMessage(client.Id, fmt.Sprintf("Тренер @%s - %s хочет стать вашим наставником. Подтвердить?",
		trainer.Username, trainer.Name))
	confirmMsg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Да", fmt.Sprintf("attach_yes:%d:%d", trainer.Id, client.Id)),
			tgbotapi.NewInlineKeyboardButtonData("Нет", fmt.Sprintf("attach_no:%d:%d", trainer.Id, client.Id)),
		),
	)

	b.api.Send(confirmMsg)

	delete(userStates, msg.From.ID)
}

func (b *Bot) handleAttachAnswer(callback *tgbotapi.CallbackQuery) {
	ctx := context.Background()

	var trainerID, clientID int64
	fmt.Sscanf(callback.Data, "attach_yes:%d:%d", &trainerID, &clientID)

	if err := b.user.AttachClient(ctx, trainerID, clientID); err != nil {
		b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Ошибка при прикреплении клиента ❗"))

		return
	}

	b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Тренер прикреплён ✔️"))
	b.api.Send(tgbotapi.NewMessage(trainerID, fmt.Sprintf("Клиент @%s прикреплён ✔️", callback.From.UserName)))

	edit := tgbotapi.NewEditMessageReplyMarkup(callback.Message.Chat.ID, callback.Message.MessageID, tgbotapi.InlineKeyboardMarkup{})
	b.api.Send(edit)
}

func (b *Bot) handleInClientDeleteClient(msg *tgbotapi.Message) {
	ctx := context.Background()

	clientID := userClients[msg.From.ID]

	if err := b.user.DeleteClient(ctx, msg.From.ID, clientID); err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при откреплении клиента ❗"))

		return
	}
}

func (b *Bot) handleTrainerListToDelete(msg *tgbotapi.Message) {
	ctx := context.Background()

	trainers, err := b.user.GetTrainersByClientId(ctx, msg.From.ID)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении списка тренеров ❗"))

		return
	}

	if len(trainers) == 0 {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "у вас нет тренера ❗"))

		return
	}

	confirmMsg := tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("Какого тренера вы хотите удалить ⁉️"))
	keyboard := tgbotapi.NewInlineKeyboardMarkup()

	for _, trainer := range trainers {
		buttonText := fmt.Sprintf("%s:%s", trainer.Username, trainer.Name)
		button := tgbotapi.NewInlineKeyboardButtonData(buttonText, fmt.Sprintf("delete_trainer_yes:%d", trainer.Id))
		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, []tgbotapi.InlineKeyboardButton{button})
	}

	confirmMsg.ReplyMarkup = keyboard

	b.api.Send(confirmMsg)
}

func (b *Bot) handleDeleteTrainer(callback *tgbotapi.CallbackQuery) {
	ctx := context.Background()

	var trainerId int64

	fmt.Sscanf(callback.Data, "delete_trainer_yes:%d", &trainerId)

	if err := b.user.DeleteClient(ctx, trainerId, callback.From.ID); err != nil {
		b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Ошибка при удалении тренера ❗"))

		return
	}

	b.api.Send(tgbotapi.NewMessage(callback.Message.Chat.ID, "Тренер откреплен ✔️"))

	edit := tgbotapi.NewEditMessageReplyMarkup(callback.Message.Chat.ID, callback.Message.MessageID, tgbotapi.InlineKeyboardMarkup{})
	b.api.Send(edit)
}

func checkInClient(trainerId int64) bool {
	_, ok := userClients[trainerId]

	return ok
}
