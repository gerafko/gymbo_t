DB_URL=postgres://gymbo:gymbo_pass@localhost:5432/gymbo_t?sslmode=disable
MIGRATIONS=./internal/db/migrations
MIGRATE_BIN=$(shell which migrate || echo "$(HOME)/go/bin/migrate")

.PHONY: migrate-install migrateup migratedown migratereset migrateforce psql

# Установка migrate с поддержкой postgres
migrate-install:
	@echo "Installing migrate with Postgres support..."
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Применение миграций
migrateup:
	$(MIGRATE_BIN) -path $(MIGRATIONS) -database "$(DB_URL)" up

# Откат миграций
migratedown:
	$(MIGRATE_BIN) -path $(MIGRATIONS) -database "$(DB_URL)" down

# Полный сброс базы и повторный запуск миграций
migratereset:
	$(MIGRATE_BIN) -path $(MIGRATIONS) -database "$(DB_URL)" drop -f
	$(MIGRATE_BIN) -path $(MIGRATIONS) -database "$(DB_URL)" up

# Принудительное выставление версии (например, make migrateforce v=2)
migrateforce:
	$(MIGRATE_BIN) -path $(MIGRATIONS) -database "$(DB_URL)" force $(v)

# Быстрое подключение в psql
psql:
	docker exec -it gymbo_postgres psql -U gymbo -d gymbo_t
