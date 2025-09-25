package db

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	Pool *pgxpool.Pool
}

// ---------- MODELS ----------

type User struct {
	Id        int64
	Role      *string
	Name      string
	Username  string
	CreatedAt time.Time
}

type List struct {
	Id       int64
	Username string
	Name     string
}

type Workout struct {
	ID        int
	UserId    int
	AuthorId  int
	Date      time.Time
	Notes     string
	CreatedAt time.Time
}

type Weight struct {
	ID        int
	UserId    int
	Date      time.Time
	Weight    float64
	CreatedAt time.Time
}

type MealPlan struct {
	ID          int
	UserId      int
	Date        time.Time
	Description string
	CreatedAt   time.Time
}

type TrainerClient struct {
	TrainerId int
	ClientId  int
	CreatedAt time.Time
}

// ---------- CONSTRUCTOR ----------

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{Pool: pool}
}
