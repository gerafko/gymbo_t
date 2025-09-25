package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---------- USER METHODS ----------

func (r *Repository) UpsertUser(ctx context.Context, id int64, role *string, name, username string) (*User, error) {
	query := `
		INSERT INTO users (id, role, name, username)
		VALUES (@id, @role, @name, @username)
		ON CONFLICT (id) DO UPDATE
		  SET name = EXCLUDED.name,
		      role = COALESCE(NULLIF(EXCLUDED.role, ''), users.role),
		      username = EXCLUDED.username
		RETURNING id, role, name, username, created_at
	`

	row := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{
		"id":       id,
		"role":     role,
		"name":     name,
		"username": username,
	})
	u := &User{}
	if err := row.Scan(&u.Id, &u.Role, &u.Name, &u.Username, &u.CreatedAt); err != nil {
		return nil, err
	}

	return u, nil
}

func (r *Repository) GetUserById(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, role, name, username, created_at
		FROM users WHERE id = @id
	`

	row := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{"id": id})
	u := &User{}
	if err := row.Scan(&u.Id, &u.Role, &u.Name, &u.Username, &u.CreatedAt); err != nil {
		return nil, err
	}

	return u, nil
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	query := `
		SELECT id, role, name, username, created_at
		FROM users WHERE username = @username
	`

	row := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{"username": username})
	u := &User{}
	if err := row.Scan(&u.Id, &u.Role, &u.Name, &u.Username, &u.CreatedAt); err != nil {
		return nil, err
	}

	return u, nil
}

func (r *Repository) UpdateUserRole(ctx context.Context, id int64, role string) error {
	query := `UPDATE users SET role = @role WHERE id = @id`
	_, err := r.Pool.Exec(ctx, query, pgx.NamedArgs{"role": role, "id": id})

	return err
}

// ---------- TRAINER-CLIENT METHODS ----------

func (r *Repository) AttachClientToTrainer(ctx context.Context, trainerID, clientID int64) error {
	query := `
		INSERT INTO trainer_clients (trainer_id, client_id)
		VALUES (@trainer_id, @client_id)
		ON CONFLICT DO NOTHING
	`

	_, err := r.Pool.Exec(ctx, query, pgx.NamedArgs{"trainer_id": trainerID, "client_id": clientID})

	return err
}

func (r *Repository) GetClientsOfTrainer(ctx context.Context, trainerID int64) ([]User, error) {
	query := `
		SELECT u.id, u.role, u.name, u.username, u.created_at
		FROM trainer_clients tc
		JOIN users u ON u.id = tc.client_id
		WHERE tc.trainer_id = @trainer_id
	`

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{"trainer_id": trainerID})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var clients []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Id, &u.Role, &u.Name, &u.Username, &u.CreatedAt); err != nil {
			return nil, err
		}

		clients = append(clients, u)
	}

	return clients, nil
}

func (r *Repository) DeleteClientFromTrainer(ctx context.Context, trainerID, clientID int64) error {
	query := `
        DELETE FROM trainer_clients
        WHERE trainer_id = @trainer_id AND client_id = @client_id
    `

	_, err := r.Pool.Exec(ctx, query, pgx.NamedArgs{"trainer_id": trainerID, "client_id": clientID})

	return err
}

func (r *Repository) GetTrainersByClient(ctx context.Context, clientID int64) ([]List, error) {
	query := `
        SELECT u.id, u.username, u.name
        FROM trainer_clients tc
        JOIN users u ON u.id = tc.trainer_id
        WHERE tc.client_id = @client_id
    `

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{"client_id": clientID})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var trainers []List
	for rows.Next() {
		var u List
		if err := rows.Scan(&u.Id, &u.Username, &u.Name); err != nil {
			return nil, err
		}

		trainers = append(trainers, u)
	}

	return trainers, nil
}

// ---------- WORKOUT METHODS ----------

func (r *Repository) CreateWorkout(ctx context.Context, authorId, userId int64, date time.Time, notes string) (*Workout, error) {
	query := `
		INSERT INTO workouts (author_id, user_id, date, notes)
		VALUES (@author_id, @user_id, @date, @notes)
		RETURNING id, user_id, author_id, date, notes, created_at
	`

	row := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{
		"author_id": authorId,
		"user_id":   userId,
		"date":      date,
		"notes":     notes,
	})

	w := &Workout{}

	if err := row.Scan(&w.ID, &w.UserId, &w.AuthorId, &w.Date, &w.Notes, &w.CreatedAt); err != nil {
		return nil, err
	}

	return w, nil
}

func (r *Repository) GetWorkoutsByUser(ctx context.Context, userId int64) ([]Workout, error) {
	query := `
		SELECT id, user_id, author_id, date, notes, created_at
		FROM workouts WHERE user_id = @user_id
		ORDER BY date DESC
	`

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{"user_id": userId})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var workouts []Workout
	for rows.Next() {
		var w Workout
		if err := rows.Scan(&w.ID, &w.UserId, &w.AuthorId, &w.Date, &w.Notes, &w.CreatedAt); err != nil {
			return nil, err
		}

		workouts = append(workouts, w)
	}

	return workouts, nil
}

func (r *Repository) GetFutureWorkoutsByUser(ctx context.Context, userId int64) ([]Workout, error) {
	today := time.Now().Truncate(24 * time.Hour)

	query := `
       SELECT id, user_id, author_id, date, notes, created_at
       FROM workouts 
       WHERE user_id = @user_id AND date >= @today
       ORDER BY date ASC
    `

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"today":   today,
	})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var workouts []Workout
	for rows.Next() {
		var w Workout
		if err := rows.Scan(&w.ID, &w.UserId, &w.AuthorId, &w.Date, &w.Notes, &w.CreatedAt); err != nil {
			return nil, err
		}

		workouts = append(workouts, w)
	}

	return workouts, nil
}

func (r *Repository) GetPeriodWorkoutsByUser(ctx context.Context, start time.Time, end time.Time, userId int64) ([]Workout, error) {
	query := `
       SELECT id, user_id, author_id, date, notes, created_at
       FROM workouts 
       WHERE user_id = @user_id 
           AND date >= @start
       	   AND date <= @end
       ORDER BY date ASC
    `

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"start":   start,
		"end":     end,
	})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var workouts []Workout
	for rows.Next() {
		var w Workout
		if err := rows.Scan(&w.ID, &w.UserId, &w.AuthorId, &w.Date, &w.Notes, &w.CreatedAt); err != nil {
			return nil, err
		}

		workouts = append(workouts, w)
	}

	return workouts, nil
}

func (r *Repository) GetTodayWorkoutsByUser(ctx context.Context, userId int64) ([]Workout, error) {
	today := time.Now().Truncate(24 * time.Hour)

	query := `
       SELECT id, user_id, author_id, date, notes, created_at
       FROM workouts 
       WHERE user_id = @user_id 
           AND date = date(@today)
       ORDER BY date ASC
    `

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"today":   today,
	})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var workouts []Workout

	for rows.Next() {
		var w Workout
		if err := rows.Scan(&w.ID, &w.UserId, &w.AuthorId, &w.Date, &w.Notes, &w.CreatedAt); err != nil {
			return nil, err
		}

		workouts = append(workouts, w)
	}

	return workouts, nil
}

func (r *Repository) UpdateWorkoutByDate(ctx context.Context, date time.Time, userId int64, notes string) (Workout, error) {
	query := `
       UPDATE workouts 
       SET notes = @notes
       WHERE user_id = @user_id 
           AND date = @date
       RETURNING id, user_id, author_id, date, notes, created_at
    `

	var w Workout

	err := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"date":    date,
		"notes":   notes,
	}).Scan(&w.ID, &w.UserId, &w.AuthorId, &w.Date, &w.Notes, &w.CreatedAt)
	if err != nil {
		return Workout{}, err
	}

	return w, nil
}

func (r *Repository) DeleteWorkoutByDate(ctx context.Context, date time.Time, userId int64) error {
	query := `
       DELETE FROM workouts 
       WHERE user_id = @user_id 
           AND date = @date
    `

	_, err := r.Pool.Exec(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"date":    date,
	})
	if err != nil {
		return err
	}

	return nil
}

// ---------- WEIGHT METHODS ----------

func (r *Repository) CreateWeightLog(ctx context.Context, userId int64, date time.Time, weight float64) (*Weight, error) {
	query := `
		INSERT INTO weight_logs (user_id, date, weight)
		VALUES (@user_id, @date, @weight)
		RETURNING id, user_id, date, weight, created_at
	`

	row := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"date":    date,
		"weight":  weight,
	})

	w := &Weight{}

	if err := row.Scan(&w.ID, &w.UserId, &w.Date, &w.Weight, &w.CreatedAt); err != nil {
		return nil, err
	}

	return w, nil
}

func (r *Repository) GetWeightsByUser(ctx context.Context, userId int64) ([]Weight, error) {
	query := `
		SELECT id, user_id, date, weight, created_at
		FROM weight_logs WHERE user_id = @user_id
		ORDER BY date DESC
	`

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{"user_id": userId})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var weights []Weight
	for rows.Next() {
		var w Weight
		if err := rows.Scan(&w.ID, &w.UserId, &w.Date, &w.Weight, &w.CreatedAt); err != nil {
			return nil, err
		}

		weights = append(weights, w)
	}

	return weights, nil
}

// ---------- MEAL METHODS ----------

func (r *Repository) CreateMealPlan(ctx context.Context, userId int64, date time.Time, description string) (*MealPlan, error) {
	query := `
		INSERT INTO meal_plans (user_id, date, description)
		VALUES (@user_id, @date, @description)
		RETURNING id, user_id, date, description, created_at
	`

	row := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{
		"user_id":     userId,
		"date":        date,
		"description": description,
	})

	m := &MealPlan{}

	if err := row.Scan(&m.ID, &m.UserId, &m.Date, &m.Description, &m.CreatedAt); err != nil {
		return nil, err
	}

	return m, nil
}

func (r *Repository) DeleteMealPlan(ctx context.Context, date time.Time, userId int64) error {
	query := `
       DELETE FROM meal_plans 
       WHERE user_id = @user_id 
           AND date = @date
    `

	_, err := r.Pool.Exec(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"date":    date,
	})
	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetMealPlansByUser(ctx context.Context, userId int64) ([]MealPlan, error) {
	query := `
		SELECT id, user_id, date, description, created_at
		FROM meal_plans WHERE user_id = @user_id
		ORDER BY date DESC
	`

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{"user_id": userId})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var meals []MealPlan

	for rows.Next() {
		var m MealPlan
		if err := rows.Scan(&m.ID, &m.UserId, &m.Date, &m.Description, &m.CreatedAt); err != nil {
			return nil, err
		}

		meals = append(meals, m)
	}

	return meals, nil
}

func (r *Repository) GetFutureMealPlansByUser(ctx context.Context, userId int64) ([]MealPlan, error) {
	today := time.Now().Truncate(24 * time.Hour)

	query := `
       SELECT id, user_id, date, description, created_at
       FROM meal_plans 
       WHERE user_id = @user_id AND date >= @today
       ORDER BY date ASC
    `

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"today":   today,
	})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var mealPlans []MealPlan

	for rows.Next() {
		var m MealPlan
		if err := rows.Scan(&m.ID, &m.UserId, &m.Date, &m.Description, &m.CreatedAt); err != nil {
			return nil, err
		}

		mealPlans = append(mealPlans, m)
	}

	return mealPlans, nil
}

func (r *Repository) GetPeriodMealPlansByUser(ctx context.Context, start time.Time, end time.Time, userId int64) ([]MealPlan, error) {
	query := `
       SELECT id, user_id, date, description, created_at
       FROM meal_plans 
       WHERE user_id = @user_id 
           AND date >= @start
           AND date <= @end
       ORDER BY date ASC
    `

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"start":   start,
		"end":     end,
	})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var mealPlans []MealPlan
	for rows.Next() {
		var m MealPlan
		if err := rows.Scan(&m.ID, &m.UserId, &m.Date, &m.Description, &m.CreatedAt); err != nil {
			return nil, err
		}

		mealPlans = append(mealPlans, m)
	}

	return mealPlans, nil
}

func (r *Repository) GetTodayMealPlansByUser(ctx context.Context, userId int64) ([]MealPlan, error) {
	today := time.Now().Truncate(24 * time.Hour)

	query := `
       SELECT id, user_id, date, description, created_at
       FROM meal_plans 
       WHERE user_id = @user_id 
           AND date = @today
       ORDER BY date ASC
    `

	rows, err := r.Pool.Query(ctx, query, pgx.NamedArgs{
		"user_id": userId,
		"today":   today,
	})
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var mealPlans []MealPlan
	for rows.Next() {
		var m MealPlan
		if err := rows.Scan(&m.ID, &m.UserId, &m.Date, &m.Description, &m.CreatedAt); err != nil {
			return nil, err
		}

		mealPlans = append(mealPlans, m)
	}

	return mealPlans, nil
}

func (r *Repository) UpdateMealPlan(ctx context.Context, userId int64, date time.Time, description string) (MealPlan, error) {
	query := `
       UPDATE meal_plans 
       SET description = @description
       WHERE user_id = @user_id 
           AND date = @date
       RETURNING id, user_id, date, description, created_at
    `

	var m MealPlan

	err := r.Pool.QueryRow(ctx, query, pgx.NamedArgs{
		"user_id":     userId,
		"date":        date,
		"description": description,
	}).Scan(&m.ID, &m.UserId, &m.Date, &m.Description, &m.CreatedAt)
	if err != nil {
		return MealPlan{}, err
	}

	return m, nil
}
