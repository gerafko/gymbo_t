package bot

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

// --- SET ROLE --- (без изменений)
func (b *Bot) handleSetRole(msg *tgbotapi.Message) {
	msgText := "Выбери роль ниже."
	msgOut := tgbotapi.NewMessage(msg.Chat.ID, msgText)
	msgOut.ReplyMarkup = roleSelectionMenu()
	b.api.Send(msgOut)
}
