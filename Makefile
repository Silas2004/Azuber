# .env einlesen und an alle Befehle weitergeben (DATABASE_URL usw.)
-include .env
export

.PHONY: run test migrate-up migrate-down

# API lokal starten
run:
	go run ./cmd/api
# Alle Tests ausführen
test:
	go test ./...
# Datenbank-Schema anlegen (braucht das Tool "migrate": github.com/golang-migrate/migrate)
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up
# Letzte Migration zurückrollen (löscht Daten!)
migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1
