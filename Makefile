#1. Поднять только БД в фоне:
bd:
	docker compose up -d db

#2. Запустить миграции:
migrate:
	docker compose run --rm migrate

#3. Запустить сервис
app:
	docker compose up -d --build app

#4. Остановить и удалить контейнеры и тома:
down:
	docker compose down -v
