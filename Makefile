.DEFAULT_GOAL := help
.PHONY: help server-setup env build up pull down restart status logs update \
	backup restore migrate-up migrate-down db run web binary website test

help: ## Diese Übersicht
	@awk -F':.*## ' '/^[a-z-]+:.*## /{printf "  make %-14s %s\n", $$1, $$2}' Makefile

# ---------- Server ----------

server-setup: ## Frischen Debian-Server einmalig einrichten (als root)
	sh scripts/server-setup.sh

env: ## .env mit zufälligem Datenbank-Passwort anlegen
	@test ! -f .env || { echo ".env gibt es schon"; exit 1; }
	@sed "s/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=$$(openssl rand -hex 24)/" .env.example > .env
	@chmod 600 .env
	@echo ".env angelegt. Jetzt anpassen: nano .env"

build: ## Images bauen (nacheinander, das schont den Arbeitsspeicher)
	docker compose build api
	docker compose build web

up: build ## Bauen und starten
	docker compose up -d

pull: ## Fertige Images holen und starten, ohne selbst zu bauen
	docker compose pull
	docker compose up -d --no-build

down: ## Stoppen, die Daten bleiben erhalten
	docker compose down

restart: ## API und Website neu starten
	docker compose restart api web

status: ## Zustand der Dienste
	docker compose ps

logs: ## Logs live ansehen (Ende mit Strg+C)
	docker compose logs -f --tail=100

update: backup ## Sichern, neuen Stand holen und neu starten
	git pull --ff-only
	$(MAKE) up
	docker image prune -f

# ---------- Datenbank ----------

backup: ## Datenbank nach backups/ sichern (14 Tage aufbewahrt)
	@mkdir -p -m 700 backups
	docker compose exec -T db pg_dump -U azuber -Fc azuber > backups/neu.tmp
	mv backups/neu.tmp backups/azuber-$$(date +%F-%H%M%S).dump
	find backups -name '*.dump' -mtime +14 -delete

restore: ## Sicherung einspielen: make restore FILE=backups/<datei>.dump
	@test -f "$(FILE)" || { echo "Aufruf: make restore FILE=backups/<datei>.dump"; exit 1; }
	docker compose stop api
	docker compose exec -T db pg_restore -U azuber -d azuber --clean --if-exists --single-transaction < "$(FILE)"
	docker compose start api

migrate-up: ## Tabellen anlegen bzw. aktualisieren
	docker compose run --rm migrate up

migrate-down: ## Letzte Änderung an den Tabellen zurücknehmen (löscht Daten!)
	docker compose run --rm migrate down 1

# ---------- Entwicklung ----------

db: ## Nur die Datenbank starten, mit Tabellen
	docker compose up -d --wait db
	$(MAKE) migrate-up

run: db ## API ohne Docker starten (braucht Go)
	go run ./cmd/api

web: ## Website mit Live-Reload starten (braucht Node.js)
	cd app && npm install && EXPO_PUBLIC_DEV_LOGIN=true npm run web

binary: ## API als Programm bauen: bin/azuber
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/azuber ./cmd/api

website: ## Website als Dateien bauen: app/dist
	cd app && npm ci && npx expo export --platform web --output-dir dist

test: ## Tests und Typprüfung
	go test ./...
	cd app && npm ci && npm run typecheck
