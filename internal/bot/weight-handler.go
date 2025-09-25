package bot

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/wcharczuk/go-chart/v2"
)

// Weight struct as provided
type Weight struct {
	ID        int
	UserID    int
	Date      time.Time
	Weight    float64
	CreatedAt time.Time
}

// --- WEIGHTS ---
func (b *Bot) handleWeights(msg *tgbotapi.Message) {
	ctx := context.Background()

	user, err := b.user.GetByTelegramID(ctx, msg.Chat.ID)
	if err != nil {
		b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start"))

		return
	}

	weights, err := b.weight.GetWeightsByUser(ctx, user.Id)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при получении данных о весе ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	if len(weights) == 0 {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "У тебя пока нет записей о весе 📭")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		return
	}

	// Сортируем веса по дате для корректного отображения на графике
	sort.Slice(weights, func(i, j int) bool {
		return weights[i].Date.Before(weights[j].Date)
	})

	// Формируем текстовый вывод
	text := "Твой вес:\n"

	for _, w := range weights {
		text += fmt.Sprintf("- %.1f кг (%s)\n", w.Weight, w.Date.Format("2006-01-02"))
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, text)
	msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
	b.api.Send(msgOut)

	// Подготовка данных для графика
	var (
		xValues []float64
		yValues []float64
		ticks   []chart.Tick
	)

	for i, w := range weights {
		xValues = append(xValues, float64(i))
		yValues = append(yValues, w.Weight)
		ticks = append(ticks, chart.Tick{Value: float64(i), Label: w.Date.Format("02.01.2006")})
	}

	// Создание линейного графика с помощью go-chart
	graph := chart.Chart{
		Title: "График изменения веса",
		TitleStyle: chart.Style{
			FontSize: 18,
		},
		XAxis: chart.XAxis{
			Name:  "Дата",
			Ticks: ticks,
			TickStyle: chart.Style{
				TextRotationDegrees: 45.0,
			},
		},
		YAxis: chart.YAxis{
			Name: "Вес (кг)",
			GridMajorStyle: chart.Style{
				StrokeColor: chart.ColorTransparent,
			},
		},
		Background: chart.Style{
			Padding: chart.Box{
				Top: 20,
			},
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				XValues: xValues,
				YValues: yValues,
				Style: chart.Style{
					StrokeColor: chart.ColorBlue,
					FillColor:   chart.ColorBlue.WithAlpha(100),
				},
			},
		},
		Height: 300,
		Width:  600,
	}

	// Рендеринг графика в байты (PNG)
	buffer := bytes.NewBuffer(nil)

	err = graph.Render(chart.PNG, buffer)
	if err != nil {
		fmt.Printf("Ошибка рендеринга графика: %v\n", err)

		delete(userStates, msg.From.ID)

		return
	}

	chartImage := buffer.Bytes()

	// Отправляем изображение графика
	photo := tgbotapi.NewPhoto(msg.Chat.ID, tgbotapi.FileBytes{
		Name:  "weight_graph.png",
		Bytes: chartImage,
	})

	photo.Caption = "График изменения веса"
	photo.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
	b.api.Send(photo)

	// Очищаем состояние после просмотра
	delete(userStates, msg.From.ID)
}

// --- ADD WEIGHT ---
func (b *Bot) handleAddWeight(msg *tgbotapi.Message) {
	ctx := context.Background()

	user, err := b.user.GetByTelegramID(ctx, msg.Chat.ID)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Ты ещё не зарегистрирован ❗ Используй /start")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		delete(userStates, msg.From.ID) // Очищаем состояние

		return
	}

	// Парсим msg.Text напрямую
	weightStr := msg.Text

	weight, err := strconv.ParseFloat(weightStr, 64)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введи вес в формате числа, например: 70.5")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)

		delete(userStates, msg.From.ID) // Очищаем состояние даже при ошибке

		return
	}

	_, err = b.weight.CreateWeightLog(ctx, user.Id, time.Now(), weight)
	if err != nil {
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Не удалось записать вес ❗")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
		b.api.Send(msgOut)
		delete(userStates, msg.From.ID) // Очищаем состояние

		return
	}

	msgOut := tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("Вес %.1f кг записан ✔️", weight))
	msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)
	b.api.Send(msgOut)

	delete(userStates, msg.From.ID) // Очищаем состояние после успеха
}
