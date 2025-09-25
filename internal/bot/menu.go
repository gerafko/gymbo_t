package bot

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

// Меню выбора роли
func roleSelectionMenu() tgbotapi.ReplyKeyboardMarkup {
	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(IAmTrainer),
			tgbotapi.NewKeyboardButton(IAmClient),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}

// Основное меню в зависимости от роли
func mainMenu(role *string, userId int64) tgbotapi.ReplyKeyboardMarkup {
	if checkInClient(userId) {
		return InClientMainMenu()
	}

	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(TodayWorkout),
			tgbotapi.NewKeyboardButton(MyWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(UserWeight),
			tgbotapi.NewKeyboardButton(Nutrition),
		},
		{
			tgbotapi.NewKeyboardButton(ChangeRole),
			tgbotapi.NewKeyboardButton(DeleteTrainer),
		},
	}
	if role != nil && *role == Trainer {
		buttons = append(buttons, []tgbotapi.KeyboardButton{
			tgbotapi.NewKeyboardButton(MyClients),
		})
	}

	buttons = append(buttons, []tgbotapi.KeyboardButton{
		tgbotapi.NewKeyboardButton(Info),
	})

	return tgbotapi.NewReplyKeyboard(buttons...)
}

// Подменю для веса (добавлена кнопка "Отмена")
func weightMenu() tgbotapi.ReplyKeyboardMarkup {
	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(ViewWeight),
			tgbotapi.NewKeyboardButton(AddWeight),
		},
		{
			tgbotapi.NewKeyboardButton(Cancel),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}

func workoutMenu(userId int64) tgbotapi.ReplyKeyboardMarkup {
	if checkInClient(userId) {
		return InClientWorkoutMenu()
	}

	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(TodayWorkout),
			tgbotapi.NewKeyboardButton(FutureWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(AddWorkouts),
			tgbotapi.NewKeyboardButton(EditWorkouts),
			tgbotapi.NewKeyboardButton(DeleteWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(PeriodWorkouts),
			tgbotapi.NewKeyboardButton(AllWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(Back),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}

func mealMenu(userId int64) tgbotapi.ReplyKeyboardMarkup {
	if checkInClient(userId) {
		return InClientMealMenu()
	}

	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(TodayMealPlan),
			tgbotapi.NewKeyboardButton(FutureMealPlans),
		},
		{
			tgbotapi.NewKeyboardButton(AddMealPlan),
			tgbotapi.NewKeyboardButton(EditMealPlan),
			tgbotapi.NewKeyboardButton(DeleteMealPlan),
		},
		{
			tgbotapi.NewKeyboardButton(PeriodMealPlans),
			tgbotapi.NewKeyboardButton(AllMealPlans),
		},
		{
			tgbotapi.NewKeyboardButton(Back),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}

func clientMenu() tgbotapi.ReplyKeyboardMarkup {
	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(ClientList),
			tgbotapi.NewKeyboardButton(AddClient),
		},
		{
			tgbotapi.NewKeyboardButton(Back),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}

// Основное меню в зависимости от роли
func InClientMainMenu() tgbotapi.ReplyKeyboardMarkup {
	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(InClientTodayWorkout),
			tgbotapi.NewKeyboardButton(InClientMyWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(InClientNutrition),
			tgbotapi.NewKeyboardButton(InClientDeleteClient),
		},
		{
			tgbotapi.NewKeyboardButton(InClientBack),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}

func InClientMealMenu() tgbotapi.ReplyKeyboardMarkup {
	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(InClientTodayMealPlan),
			tgbotapi.NewKeyboardButton(InClientFutureMealPlans),
		},
		{
			tgbotapi.NewKeyboardButton(InClientAddMealPlan),
			tgbotapi.NewKeyboardButton(InClientEditMealPlan),
			tgbotapi.NewKeyboardButton(InClientDeleteMealPlan),
		},
		{
			tgbotapi.NewKeyboardButton(InClientPeriodMealPlans),
			tgbotapi.NewKeyboardButton(InClientAllMealPlans),
		},
		{
			tgbotapi.NewKeyboardButton(Back),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}

func InClientWorkoutMenu() tgbotapi.ReplyKeyboardMarkup {
	buttons := [][]tgbotapi.KeyboardButton{
		{
			tgbotapi.NewKeyboardButton(InClientTodayWorkout),
			tgbotapi.NewKeyboardButton(InClientFutureWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(InClientAddWorkouts),
			tgbotapi.NewKeyboardButton(InClientEditWorkouts),
			tgbotapi.NewKeyboardButton(InClientDeleteWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(InClientPeriodWorkouts),
			tgbotapi.NewKeyboardButton(InClientAllWorkouts),
		},
		{
			tgbotapi.NewKeyboardButton(Back),
		},
	}
	return tgbotapi.NewReplyKeyboard(buttons...)
}
