# azuber API

Backend der Mitfahrbörse **azuber**: Schüler bieten Fahrten an, andere fragen einen Platz an,
der Fahrer bestätigt, und am Ende teilen sich alle das Spritgeld.

Geschrieben in Go, Daten in PostgreSQL, Anmeldung über Microsoft (Schulkonto).

## Schnellstart

```sh
cp .env.example .env      # Werte eintragen, für lokal reicht DATABASE_URL + DEV_LOGIN=true
make migrate-up           # Tabellen anlegen (Tool: github.com/golang-migrate/migrate)
make run                  # API läuft auf http://localhost:8080
```

API-Doku zum Ausprobieren: **http://localhost:8080/docs**.
Dort mit `POST /auth/dev-login` anmelden und das Token oben unter **Authorize** eintragen.

## Aufbau

```
cmd/api/main.go           Start: Konfiguration laden, alles zusammenstecken, Server starten
internal/
  config/                 Umgebungsvariablen lesen
  http/                   Routen, Middleware, Fehler → Statuscodes; je Ressource eine Datei
                          mit Handlern und DTOs (auth, me, vehicles, rides)
  service/                Anwendungsfälle: Fahrt anbieten, Platz anfragen, absagen, bewerten …
  domain/                 Fachliche Typen und Regeln, ohne Datenbank oder HTTP
  repository/postgres/    Alle SQL-Abfragen
  adapter/                Externe Dienste: Microsoft-Login, Google Routes, Expo Push
migrations/               Datenbankschema
```

Die Schichten rufen sich nur von oben nach unten auf:

```
http  →  service  →  repository/postgres  →  Datenbank
            ↓
          domain     (wird von allen benutzt, hängt selbst von nichts ab)
```

## Was passiert bei einem Request?

Beispiel: Mitfahrer fragt einen Platz an, also `POST /api/v1/rides/{id}/participants`.

1. **`http/router.go`**: Die Route zeigt auf `h.requestSeat`. Vorher prüft `requireAuth`
   das Bearer-Token und legt die User-ID im Request ab.
2. **`http/rides.go`**: Der Handler liest die Fahrt-ID aus dem Pfad und ruft den Service auf.
   Er enthält keine Logik.
3. **`service/rides.go`** (`RequestSeat`): Sperrt die Fahrt in einer Transaktion, prüft die Regeln
   (nicht die eigene Fahrt, noch nicht losgefahren, noch ein Platz frei) und speichert die Anfrage.
   Danach bekommt der Fahrer eine Benachrichtigung.
4. **`repository/postgres/`**: Führt das SQL aus.
5. **`http/respond.go`**: Klappt alles, gibt es `204`. Bei einem Fehler wie `domain.ErrRideFull`
   macht `writeError` daraus `409` mit deutschem Text für die App.

## Begriffe

| Begriff        | Bedeutung                                                                 |
|----------------|---------------------------------------------------------------------------|
| Route          | Strecke Start → Ziel mit Distanz und Fahrzeit                             |
| Ride (Fahrt)   | Eine konkrete Fahrt an einem Tag, mit Auto und Anzahl freier Plätze       |
| Series (Serie) | Regelmäßige Fahrt (z. B. Mo–Fr). Beim Anlegen entstehen alle Fahrten sofort |
| Participation  | Teilnahme eines Mitfahrers: `angefragt` → `bestaetigt` / `abgelehnt`, oder `storniert` |
| Notification   | Eintrag in der Glocke der App, dazu ggf. eine Push-Nachricht             |

## Konventionen

- **Fehler**: Fachliche Fehler stehen in `domain/errors.go`. Für ungültige Eingaben gibt es
  `domain.Invalid("feld", "Text")`, die App zeigt den Text direkt am Feld an.
- **Neuer Endpunkt**: Route in `router.go`, Handler in der Datei der Ressource, Logik im passenden Service,
  SQL im Repository. Danach `docs/openapi.yaml` ergänzen.
- **Zeiten** sind in der API immer RFC 3339 mit Zeitzone. Datum und Uhrzeit aus der App gelten
  als Europe/Berlin (`domain.Berlin`).
- **Geld** immer in Cent (`int`), nie als Kommazahl.

## Tests

```sh
make test
```

Getestet sind die Fachlogik (`domain`), der Strecken-Cache und die Sicherheitsprüfungen der
Konfiguration. SQL und Services brauchen eine Datenbank und sind (noch) nicht automatisch getestet.

## Produktion

Checkliste vor dem Livegang:

- **Microsoft**: `MICROSOFT_TENANT_ID` auf die Tenant-ID der Schule setzen. Bei `organizations`
  zusätzlich `MICROSOFT_ALLOWED_TENANT_IDS`, sonst lässt sich die Domain-Sperre umgehen.
  Auch wenn Entra die Organisationen schon begrenzt: die Liste im Backend ist die zweite Absicherung,
  falls die Einstellung im Portal einmal geändert wird.
- **Entra-App-Registrierung**: Unter *Authentifizierung* „ID-Token (implizit)“ ausschalten. Die App meldet
  sich per Auth-Code + PKCE an (`expo-auth-session`), der implizite Flow wird nicht gebraucht.
- **`DEV_LOGIN` aus.** Der Server startet nicht, wenn es zusammen mit Microsoft aktiv ist.
- **`CLIENT_IP_HEADER`**: hinter Cloudflare Tunnel `CF-Connecting-IP`, nur hinter nginx
  `X-Real-IP` (dort `proxy_set_header X-Real-IP $remote_addr;`). Sonst sehen alle Nutzer
  dieselbe Proxy-IP und teilen sich das Login-Limit. Die API selbst nur auf `127.0.0.1`
  bzw. im internen Netz erreichbar machen, nicht direkt aus dem Internet.
- **Google Routes**: In der Google Cloud ein Tageskontingent für die Routes API setzen.
  Die API cacht Strecken 24 h und begrenzt auf 20 Abfragen pro Minute und Nutzer.
- **HTTPS** macht der Reverse Proxy; die API selbst spricht nur HTTP.
- **Datenbank**: `sslmode=require` in `DATABASE_URL`, regelmäßige Backups.
- `LOG_FORMAT=json` für Log-Sammler. Request-Logs enthalten Pfad, Status und IP, aber keine
  Query-Strings (die Suche enthält Ortsangaben).
- **PostgreSQL** ab Version 10. Unter 13 legt die Migration die Extension `pgcrypto` an (für
  `gen_random_uuid()`), dafür braucht der DB-Nutzer beim ersten `migrate-up` das Recht dazu.

Die API räumt stündlich abgelaufene Sessions und Benachrichtigungen älter als 90 Tage auf.
Beim Herunterfahren (SIGTERM) laufen offene Requests und Push-Versände noch zu Ende.
