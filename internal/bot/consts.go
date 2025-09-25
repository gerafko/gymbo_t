package bot

const (
	MyWorkouts              = "🏋 Мои тренировки"
	InClientMyWorkouts      = "*🏋 Тренировки клиента"
	TodayWorkout            = "💪🌝 Тренировка на сегодня"
	InClientTodayWorkout    = "*💪🌝 Тренировка на сегодня"
	FutureWorkouts          = "👁 Посмотреть будущие тренировки"
	InClientFutureWorkouts  = "*👁 Посмотреть будущие тренировки"
	AllWorkouts             = "🧳 Посмотреть все тренировки"
	InClientAllWorkouts     = "*🧳 Посмотреть все тренировки"
	PeriodWorkouts          = "🌗 Посмотреть тренировки за период"
	InClientPeriodWorkouts  = "*🌗 Посмотреть тренировки за период"
	AddWorkouts             = "➕ Добавить"
	InClientAddWorkouts     = "*➕ Добавить треню"
	EditWorkouts            = "🎛 Изменить"
	InClientEditWorkouts    = "*🎛 Изменить"
	DeleteWorkouts          = "🚮 Удалить"
	InClientDeleteWorkouts  = "*🚮 Удалить"
	UserWeight              = "📊 Вес"
	Nutrition               = "🍴 Питание"
	InClientNutrition       = "*🍴 Питание"
	AddMealPlan             = "➕ Добавить меню"
	InClientAddMealPlan     = "*➕ Добавить меню"
	DeleteMealPlan          = "🚮 Удалить меню"
	InClientDeleteMealPlan  = "*🚮 Удалить меню"
	EditMealPlan            = "🎛 Изменить меню"
	InClientEditMealPlan    = "*🎛 Изменить меню"
	AllMealPlans            = "🧳 Посмотреть все меню"
	InClientAllMealPlans    = "*🧳 Посмотреть все меню"
	PeriodMealPlans         = "🌗 Посмотреть меню за период"
	InClientPeriodMealPlans = "*🌗 Посмотреть меню за период"
	TodayMealPlan           = "🍗 Меню на сегодня"
	InClientTodayMealPlan   = "*🍗 Меню на сегодня"
	FutureMealPlans         = "🍴 Меню на будущее"
	InClientFutureMealPlans = "*🍴 Меню на будущее"
	ChangeRole              = "⚙️ Сменить роль"
	Info                    = "ℹ️ Инфо"
	MyClients               = "👥 Мои клиенты"
	IAmTrainer              = "Я тренер"
	IAmClient               = "Я занимаюсь сам"
	ViewWeight              = "👁 Посмотреть вес"
	AddWeight               = "➕ Внести вес"
	Cancel                  = "❌ Отмена"
	Back                    = "⬅️ Назад"
	InClientBack            = "*⬅️ Назад"
	ClientList              = "📑 Список клиентов"
	AddClient               = "🪪 Добавить клиента"
	DeleteTrainer           = "💔 Удалить тренера"
	InClientDeleteClient    = "*💔 Удалить клиента"
)

const (
	Trainer = "trainer"
	Client  = "client"
)

var CaseValues = []string{
	MyWorkouts,
	InClientMyWorkouts,
	TodayWorkout,
	InClientTodayWorkout,
	FutureWorkouts,
	InClientFutureWorkouts,
	AllWorkouts,
	InClientAllWorkouts,
	PeriodWorkouts,
	InClientPeriodWorkouts,
	AddWorkouts,
	InClientAddWorkouts,
	EditWorkouts,
	InClientEditWorkouts,
	DeleteWorkouts,
	InClientDeleteWorkouts,
	UserWeight,
	Nutrition,
	InClientNutrition,
	AddMealPlan,
	InClientAddMealPlan,
	DeleteMealPlan,
	InClientDeleteMealPlan,
	EditMealPlan,
	InClientEditMealPlan,
	AllMealPlans,
	InClientAllMealPlans,
	PeriodMealPlans,
	InClientPeriodMealPlans,
	TodayMealPlan,
	InClientTodayMealPlan,
	FutureMealPlans,
	InClientFutureMealPlans,
	ChangeRole,
	Info,
	MyClients,
	IAmTrainer,
	IAmClient,
	ViewWeight,
	AddWeight,
	Cancel,
	Back,
	InClientBack,
	ClientList,
	AddClient,
	InClientDeleteClient,
	DeleteTrainer,
}

const (
	AwaitingWeight             = "awaiting_weight"
	AwaitingWorkoutDate        = "awaiting_workout_date"
	AwaitingWorkout            = "awaiting_workout"
	AwaitingPeriodWorkout      = "awaiting_period_workout"
	AwaitingChangeDateWorkout  = "awaiting_change_date_workout"
	AwaitingChangeWorkout      = "awaiting_change_workout"
	AwaitingDeleteDateWorkout  = "awaiting_delete_date_workout"
	AwaitingDateMealPlan       = "awaiting_date_meal_plan"
	AwaitingMealPlan           = "awaiting_meal_plan"
	AwaitingDateDeleteMealPlan = "awaiting_date_delete_meal_plan"
	AwaitingDateChangeMealPlan = "awaiting_date_change_meal_plan"
	AwaitingUpdateMealPlan     = "awaiting_update_meal_plan"
	AwaitingPeriodMealPlan     = "awaiting_period_meal_plan"
	AwaitingClientAccountIn    = "awaiting_client_account_in"
	AwaitingClientAccountAdd   = "awaiting_client_account_add"
)

// CaseStateValues - срез всех констант для проверки
var CaseStateValues = []string{
	AwaitingWeight,
	AwaitingWorkoutDate,
	AwaitingWorkout,
	AwaitingPeriodWorkout,
	AwaitingChangeDateWorkout,
	AwaitingChangeWorkout,
	AwaitingDeleteDateWorkout,
	AwaitingDateMealPlan,
	AwaitingMealPlan,
	AwaitingDateDeleteMealPlan,
	AwaitingDateChangeMealPlan,
	AwaitingUpdateMealPlan,
	AwaitingPeriodMealPlan,
}

func isInCaseValues(value string) bool {
	for _, v := range CaseValues {
		if v == value {
			return true
		}
	}
	return false
}
