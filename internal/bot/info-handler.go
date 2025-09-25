package bot

import (
	"context"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// --- INFO ---
func (b *Bot) handleInfo(msg *tgbotapi.Message) {
	ctx := context.Background()

	user, err := b.user.GetByTelegramID(ctx, msg.From.ID)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Сначала зарегистрируйся через /start"))

		return
	}

	text := "📋 Доступные команды:\n\n" +
		"🏋 Мои тренировки — посмотреть тренировки\n" +
		"➕ Добавить тренировку — создать тренировку\n" +
		"📊 Вес — вести дневник веса\n" +
		"🍴 Питание — вести рацион\n" +
		"⚙️ Сменить роль — сменить свою роль\n" +
		"ℹ️ Инфо — показать это меню\n"

	if *user.Role == Trainer {
		text += "👥 Мои клиенты — управление клиентами\n"
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
	b.api.Send(msgOut)
}
