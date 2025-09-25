package bot

import (
	"context"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"gymbo_t/utils"
)

// Хранилище состояний пользователей (для ожидания ввода веса) - используем From.Id
var userStates = make(map[int64]map[string]string)

// Хранилище выбранных клиентов - используем From.Id
var userClients = make(map[int64]int64)

// --- START --- (без изменений)
func (b *Bot) handleStart(msg *tgbotapi.Message) {
	msgText := "Привет! 👋 Выбери свою роль ниже."
	msgOut := tgbotapi.NewMessage(msg.Chat.ID, msgText)
	msgOut.ReplyMarkup = roleSelectionMenu()

	b.api.Send(msgOut)
}

func (b *Bot) handleMessage(msg *tgbotapi.Message) {
	ctx := context.Background()

	var menu tgbotapi.ReplyKeyboardMarkup

	user, err := b.user.GetByTelegramID(ctx, msg.Chat.ID)
	if err != nil {
		menu = roleSelectionMenu()
	} else {
		menu = mainMenu(user.Role, msg.From.ID)
	}

	userID := msg.From.ID // Унифицируем Id для состояний

	delete(userStates, msg.From.ID)

	switch msg.Text {
	case MyWorkouts, InClientMyWorkouts:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Выбери действие:")
		msgOut.ReplyMarkup = workoutMenu(msg.From.ID)

		b.api.Send(msgOut)
	case TodayWorkout, InClientTodayWorkout:
		b.handleMyTodayWorkouts(msg)
	case FutureWorkouts, InClientFutureWorkouts:
		b.handleMyFutureWorkouts(msg)
	case AllWorkouts, InClientAllWorkouts:
		b.handleMyWorkouts(msg)
	case PeriodWorkouts, InClientPeriodWorkouts:
		userStates[userID] = map[string]string{"state": AwaitingPeriodWorkout}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите желаемые даты через пробел: 10.10.2010 12.12.2012")

		b.api.Send(msgOut)
	case AddWorkouts, InClientAddWorkouts:
		userStates[userID] = map[string]string{"state": AwaitingWorkoutDate}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите дату тренировки")

		b.api.Send(msgOut)
	case EditWorkouts, InClientEditWorkouts:
		userStates[userID] = map[string]string{"state": AwaitingChangeDateWorkout}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите дату тренировки, которую хотите изменить: 12.12.2012")

		b.api.Send(msgOut)
	case DeleteWorkouts, InClientDeleteWorkouts:
		userStates[userID] = map[string]string{"state": AwaitingDeleteDateWorkout}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите дату тренировки, которую хотите удалить: 12.12.2012")

		b.api.Send(msgOut)
	case UserWeight:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Выбери действие:")
		msgOut.ReplyMarkup = weightMenu()

		b.api.Send(msgOut)
	case Nutrition, InClientNutrition:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Выбери действие:")
		msgOut.ReplyMarkup = mealMenu(msg.From.ID)

		b.api.Send(msgOut)
	case AddMealPlan, InClientAddMealPlan:
		userStates[userID] = map[string]string{"state": AwaitingDateMealPlan}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите дату меню, которое хотите добавить: 12.12.2012")

		b.api.Send(msgOut)
	case DeleteMealPlan, InClientDeleteMealPlan:
		userStates[userID] = map[string]string{"state": AwaitingDateDeleteMealPlan}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите дату меню, которое хотите удалить: 12.12.2012")

		b.api.Send(msgOut)
	case EditMealPlan, InClientEditMealPlan:
		userStates[userID] = map[string]string{"state": AwaitingDateChangeMealPlan}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите дату меню, которое хотите изменить: 12.12.2012")

		b.api.Send(msgOut)
	case AllMealPlans, InClientAllMealPlans:
		b.handleMealPlans(msg)
	case PeriodMealPlans, InClientPeriodMealPlans:
		userStates[userID] = map[string]string{"state": AwaitingPeriodMealPlan}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введите желаемые даты через пробел: 10.10.2010 12.12.2012")

		b.api.Send(msgOut)
	case TodayMealPlan, InClientTodayMealPlan:
		b.handleMyTodayMealPlans(msg)
	case FutureMealPlans, InClientFutureMealPlans:
		b.handleMyFutureMealPlans(msg)
	case ChangeRole:
		b.handleSetRole(msg)
	case Info:
		b.handleInfo(msg)
	case MyClients:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Выбери действие:")
		msgOut.ReplyMarkup = clientMenu()

		b.api.Send(msgOut)
	case ClientList:
		b.handleClientsList(msg)
	case IAmTrainer:
		user, err := b.user.UpsertUser(ctx, msg.From.ID, utils.Ptr(Trainer), msg.From.FirstName, msg.From.UserName)
		if err != nil {
			b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при установке роли ❗"))

			return
		}

		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Теперь ты тренер ✔️")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)

		b.api.Send(msgOut)
	case IAmClient:
		user, err := b.user.UpsertUser(ctx, msg.From.ID, utils.Ptr(Client), msg.From.FirstName, msg.From.UserName)
		if err != nil {
			b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при установке роли ❗"))
			return
		}

		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Теперь ты занимаешься сам ✔️")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)

		b.api.Send(msgOut)
	case ViewWeight:
		b.handleWeights(msg)
	case AddWeight:
		userStates[userID] = map[string]string{"state": AwaitingWeight}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Введи вес в формате числа (например, 70.5):")

		b.api.Send(msgOut)
	case Cancel:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Действие отменено.")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)

		b.api.Send(msgOut)
	case Back:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Главное меню")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)

		b.api.Send(msgOut)
	case InClientBack:
		delete(userClients, msg.From.ID)
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Главное меню")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)

		b.api.Send(msgOut)
	case AddClient:
		delete(userClients, msg.From.ID)

		b.handleAttach(msg)
	case InClientDeleteClient:
		b.handleInClientDeleteClient(msg)

		delete(userClients, msg.From.ID)
		delete(userStates, msg.From.ID)

		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Клиент успешно откреплен")
		msgOut.ReplyMarkup = mainMenu(user.Role, msg.From.ID)

		b.api.Send(msgOut)
	case DeleteTrainer:
		b.handleTrainerListToDelete(msg)
	default:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Неизвестная команда ❓")
		msgOut.ReplyMarkup = menu
		b.api.Send(msgOut)
	}
}

func (b *Bot) handleMessageWithState(msg *tgbotapi.Message, params map[string]string) {
	ctx := context.Background()

	var menu tgbotapi.ReplyKeyboardMarkup

	user, err := b.user.GetByTelegramID(ctx, msg.Chat.ID)
	if err != nil {
		menu = roleSelectionMenu()
	} else {
		menu = mainMenu(user.Role, msg.From.ID)
	}

	state := params["state"]
	switch state {
	case AwaitingWeight:
		_, err := strconv.ParseFloat(msg.Text, 64)
		if err == nil {
			b.handleAddWeight(msg)

			return
		}

		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Пожалуйста, введи только число для веса (например, 70.5)")
		b.api.Send(msgOut)

		return
	case AwaitingWorkoutDate:
		_, err := utils.StrToTime(msg.Text)
		if err != nil {
			msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗")
			b.api.Send(msgOut)

			return
		}

		userStates[msg.From.ID] = map[string]string{"state": AwaitingWorkout, "date": msg.Text}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Пожалуйста, введи описание тренировки")

		b.api.Send(msgOut)

		return
	case AwaitingWorkout:
		b.handleAddWorkout(msg, userStates[msg.From.ID])

		var msgOut tgbotapi.MessageConfig

		b.api.Send(msgOut)
		delete(userStates, msg.From.ID)

		return
	case AwaitingPeriodWorkout:
		b.handleMyPeriodWorkouts(msg, userStates[msg.From.ID])

		var msgOut tgbotapi.MessageConfig

		b.api.Send(msgOut)
		delete(userStates, msg.From.ID)

		return
	case AwaitingChangeDateWorkout:
		_, err := utils.StrToTime(msg.Text)
		if err != nil {
			msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗")
			b.api.Send(msgOut)

			return
		}

		userStates[msg.From.ID] = map[string]string{"state": AwaitingChangeWorkout, "date": msg.Text}
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Пожалуйста, введи описание тренировки")
		b.api.Send(msgOut)

		return
	case AwaitingChangeWorkout:
		b.handleUpdateMyWorkout(msg, userStates[msg.From.ID])

		var msgOut tgbotapi.MessageConfig

		b.api.Send(msgOut)

		delete(userStates, msg.From.ID)

		return
	case AwaitingDeleteDateWorkout:
		_, err := utils.StrToTime(msg.Text)
		if err != nil {
			msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗")
			b.api.Send(msgOut)

			return
		}

		b.handleDeleteMyWorkout(msg, userStates[msg.From.ID])

		delete(userStates, msg.From.ID)
	case AwaitingDateMealPlan:
		_, err := utils.StrToTime(msg.Text)
		if err != nil {
			msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗")
			b.api.Send(msgOut)

			return
		}

		userStates[msg.From.ID] = map[string]string{"state": AwaitingMealPlan, "date": msg.Text}

		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Пожалуйста, введи содержание меню")
		b.api.Send(msgOut)
	case AwaitingMealPlan:
		b.handleAddMealPlan(msg, userStates[msg.From.ID])

		var msgOut tgbotapi.MessageConfig

		b.api.Send(msgOut)
		delete(userStates, msg.From.ID)
	case AwaitingDateDeleteMealPlan:
		_, err := utils.StrToTime(msg.Text)
		if err != nil {
			msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗")
			b.api.Send(msgOut)

			return
		}

		b.handleDeleteMealPlan(msg, userStates[msg.From.ID])

		delete(userStates, msg.From.ID)
	case AwaitingDateChangeMealPlan:
		_, err := utils.StrToTime(msg.Text)
		if err != nil {
			msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Дата введена не верно ❗")
			b.api.Send(msgOut)

			return
		}

		userStates[msg.From.ID] = map[string]string{"state": AwaitingUpdateMealPlan, "date": msg.Text}

		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Пожалуйста, введи содержание меню")
		b.api.Send(msgOut)
	case AwaitingUpdateMealPlan:
		b.handleUpdateMealPlan(msg, userStates[msg.From.ID])
		delete(userStates, msg.From.ID)
	case AwaitingPeriodMealPlan:
		b.handleMyPeriodMealPlans(msg, userStates[msg.From.ID])

		var msgOut tgbotapi.MessageConfig

		b.api.Send(msgOut)
		delete(userStates, msg.From.ID)

		return
	case AwaitingClientAccountAdd:
		b.handleAttachInvite(msg)
	default:
		msgOut := tgbotapi.NewMessage(msg.Chat.ID, "Неизвестная команда ❓")
		msgOut.ReplyMarkup = menu
		b.api.Send(msgOut)
	}
}

func (b *Bot) handleCallbackQuery(callback *tgbotapi.CallbackQuery) {
	data := callback.Data
	switch {
	case strings.HasPrefix(data, "in_client:"):
		b.handleClientMenu(callback)
	case strings.HasPrefix(data, "attach_yes:"):
		b.handleAttachAnswer(callback)
	case strings.HasPrefix(data, "delete_trainer_yes:"):
		b.handleDeleteTrainer(callback)
	}
}
