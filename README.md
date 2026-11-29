# azuber

Mitfahrbörse für Schüler und Azubis: Fahrten anbieten, Plätze anfragen, Spritgeld teilen.

- **API** in Go, Daten in PostgreSQL
- **Website und App** in React Native (Expo)
- **Anmeldung** über das Microsoft-Schulkonto

Ein Schulprojekt, betrieben mit Docker Compose. Ein Server mit 2 GB RAM reicht.

## Inhalt

1. [Server einrichten](#server-einrichten)
2. [Alltag](#alltag)
3. [Microsoft-Anmeldung](#microsoft-anmeldung)
4. [Google Maps](#google-maps)
5. [Testen ohne Microsoft](#testen-ohne-microsoft)
6. [Apps](#apps)
7. [Entwicklung](#entwicklung)
8. [Rechtliches](#rechtliches)
9. [Übergabe](#übergabe)
10. [Wenn etwas nicht geht](#wenn-etwas-nicht-geht)

## Server einrichten

Gebraucht werden ein Server mit **Debian 13**, eine Domain und ein SSH-Schlüssel.

**1. Domain:** Beim DNS-Anbieter einen `A`-Eintrag auf die IPv4-Adresse des Servers anlegen.
Keinen `AAAA`-Eintrag. Bei Cloudflare den Proxy ausschalten („Nur DNS“, graue Wolke).

**2. SSH-Schlüssel** auf dem Server hinterlegen (vom eigenen Rechner aus):

```sh
ssh-copy-id root@SERVER-IP
```

**3. Projekt holen und Server vorbereiten** (auf dem Server):

```sh
apt update && apt install -y git make
git clone https://github.com/Silas2004/Azuber.git /opt/azuber
cd /opt/azuber
make server-setup
```

Das installiert Docker, richtet 2 GB Swap, die Firewall (nur SSH und Web), automatische
Sicherheitsupdates und ein tägliches Backup ein. Danach ist die Anmeldung per Passwort abgeschaltet.

**4. Einstellungen eintragen:**

```sh
make env
nano .env
```

| Einstellung | Wert |
|---|---|
| `DOMAIN` | die eigene Domain, z. B. `azuber.de` |
| `BIND_IP` | `0.0.0.0` |
| `MICROSOFT_CLIENT_ID`, `MICROSOFT_TENANT_ID` | siehe [Microsoft-Anmeldung](#microsoft-anmeldung) |
| `IMPRESSUM_...` | Name, Anschrift und E-Mail des Betreibers |
| `GOOGLE_ROUTES_API_KEY` | siehe [Google Maps](#google-maps) |

**5. Starten:**

```sh
make up
```

Der erste Start dauert einige Minuten. Danach läuft die Seite unter `https://DOMAIN`,
das HTTPS-Zertifikat kommt automatisch.

## Alltag

Alle Befehle im Ordner `/opt/azuber`. `make` ohne Zusatz zeigt die Übersicht.

| Befehl | Wirkung |
|---|---|
| `make up` | bauen und starten, auch nach Änderungen an `.env` |
| `make update` | Backup, neuen Stand holen, neu starten |
| `make status` | läuft alles? |
| `make logs` | Meldungen live ansehen |
| `make restart` | API und Website neu starten |
| `make down` | stoppen, die Daten bleiben |
| `make backup` | Datenbank sichern |
| `make restore FILE=backups/<datei>.dump` | Sicherung einspielen |

Nach einem Neustart des Servers startet alles von selbst.

### Backups

Jede Nacht um 03:00 Uhr entsteht eine Sicherung in `backups/`, sie wird 14 Tage aufbewahrt.
Sie liegt auf demselben Server. Deshalb regelmäßig eine Kopie woanders ablegen:

```sh
scp "root@SERVER-IP:/opt/azuber/backups/*.dump" .
```

Die Datei `.env` ebenfalls sicher aufbewahren, sie enthält das Datenbank-Passwort.

## Microsoft-Anmeldung

Im [Entra Admin Center](https://entra.microsoft.com) unter **App-Registrierungen** eine neue App anlegen.

1. Unter **Authentifizierung** zwei Plattformen eintragen:
   - **Single-Page-Anwendung:** `https://DOMAIN` (zum Entwickeln auch `http://localhost:8081`)
   - **Mobile und Desktopanwendungen:** `azuber://auth`
2. Die Häkchen bei „Zugriffstoken“ und „ID-Token“ (impliziter Fluss) leer lassen.
3. Die **Anwendungs-ID** als `MICROSOFT_CLIENT_ID` in die `.env` schreiben. Ein Client-Secret braucht es nicht.

Welche Konten sich anmelden dürfen:

- **App liegt im Mandanten der Schule** (am einfachsten): `MICROSOFT_TENANT_ID` = Mandanten-ID der Schule.
- **App liegt in einem anderen Mandanten:** Konten aus anderen Organisationen zulassen,
  `MICROSOFT_TENANT_ID=organizations` und `MICROSOFT_ALLOWED_TENANT_IDS` = Mandanten-ID der Schule.

Beim ersten Anmelden wählt jeder einen Anzeigenamen.

## Google Maps

Ohne Schlüssel rechnet azuber immer mit 12 km und 25 Minuten und schlägt keine Adressen vor.

In der [Google Cloud Console](https://console.cloud.google.com) ein Projekt anlegen,
**Routes API** und **Places API (New)** aktivieren, einen API-Schlüssel erstellen und als
`GOOGLE_ROUTES_API_KEY` eintragen. Den Schlüssel auf diese beiden APIs und die Server-IP
beschränken und ein Tageslimit setzen, damit keine unerwarteten Kosten entstehen.

## Testen ohne Microsoft

Mit `DEV_LOGIN=true` kann sich jeder unter beliebigem Namen anmelden. Deshalb **nie öffentlich**:

```env
DOMAIN=:80
BIND_IP=127.0.0.1
DEV_LOGIN=true
MICROSOFT_CLIENT_ID=
```

Nach `make up` vom eigenen Rechner einen Tunnel öffnen und `http://localhost:8080` aufrufen:

```sh
ssh -L 8080:127.0.0.1:80 root@SERVER-IP
```

## Apps

GitHub Actions baut die Android- und iOS-App: **Actions → Apps → Run workflow**, oder durch
einen Tag wie `v1.0.0`. Die Dateien hängen danach am Lauf zum Herunterladen.

Bei privaten Repositories zählen macOS-Minuten zehnfach, der Build läuft deshalb nicht bei jedem Push.

### Einstellungen

In GitHub unter **Settings → Secrets and variables → Actions**.

**Variables** (wie in der `.env`): `DOMAIN`, `MICROSOFT_CLIENT_ID`, `MICROSOFT_TENANT_ID`,
`IMPRESSUM_NAME`, `IMPRESSUM_STRASSE`, `IMPRESSUM_ORT`, `IMPRESSUM_EMAIL`, `HOSTING`

**Secrets** für die Stores. Ohne sie entsteht nur eine Test-APK und eine unsignierte IPA.

| Secret | Woher |
|---|---|
| `ANDROID_KEYSTORE` | Keystore-Datei, Base64-kodiert |
| `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_PASSWORD` | beim Erstellen vergeben |
| `ANDROID_KEY_ALIAS` | `azuber` |
| `APPLE_TEAM_ID` | developer.apple.com → Membership |
| `APPSTORE_API_KEY` | Inhalt der `.p8`-Datei |
| `APPSTORE_API_KEY_ID`, `APPSTORE_API_ISSUER_ID` | App Store Connect → Benutzer und Zugriff → Integrationen (Rolle Admin) |

Android-Keystore einmalig erstellen:

```sh
keytool -genkeypair -v -keystore azuber.keystore -alias azuber -keyalg RSA -keysize 2048 -validity 10000
base64 -w0 azuber.keystore
```

**Den Keystore und die Passwörter gut aufheben.** Ohne sie sind keine Updates der App möglich.

### Veröffentlichen

- **Google Play** (einmalig 25 USD): die `.aab`-Datei hochladen. Neue private Konten müssen
  die App vorher einige Zeit mit Testern prüfen.
- **App Store** (99 USD im Jahr): die `.ipa` mit der App „Transporter“ hochladen.
- Beide verlangen die Datenschutz-Adresse `https://DOMAIN/datenschutz` und für die Prüfung
  ein Testkonto zum Anmelden. Für die Kontolöschung `https://DOMAIN` angeben (Profil → Konto löschen).
- Vor einem neuen Release `version` in `app/app.json` erhöhen.

## Entwicklung

Gebraucht werden Go, Node.js 22 oder neuer, Docker und make.

```sh
make env       # in .env DEV_LOGIN=true setzen
make run       # Datenbank und API auf http://localhost:8080
make web       # zweites Terminal: Website auf http://localhost:8081
make test      # Tests und Typprüfung
```

Die API-Doku liegt unter http://localhost:8080/docs (nur lokal, nicht über die Website erreichbar).

Weitere Befehle: `make binary` (API als Programm), `make website` (Website als Dateien),
`make db`, `make migrate-up`, `make migrate-down`.

### Aufbau

```
cmd/api/              Start der API
internal/
  http/               Routen und Handler
  service/            Abläufe: Fahrt anbieten, Platz anfragen, absagen …
  domain/             Regeln und Berechnungen
  repository/         SQL-Abfragen
  adapter/            Microsoft, Google, Push
  config/             Einstellungen aus der .env
migrations/           Tabellen der Datenbank
app/
  app/                Seiten
  src/                Bausteine, Dialoge, API-Zugriff
  Caddyfile           Webserver
docker-compose.yml    db, migrate, api, web
Makefile              alle Befehle
```

Eine Anfrage läuft von `http` über `service` nach `repository`.
Neue Funktionen: Route in `router.go`, Handler, Logik im Service, SQL im Repository,
Doku in `internal/http/docs/openapi.yaml`. Geldbeträge sind immer Cent, Zeiten deutsche Zeit.

Tabellen ändern: neue Dateien `migrations/000003_name.up.sql` und `.down.sql` anlegen.

Push-Nachrichten verschickt die API bereits, die App meldet aber noch keine Geräte an.

## Rechtliches

Auch ein privat betriebenes Projekt für andere braucht das. Keine Rechtsberatung.

- [ ] **Impressum:** `IMPRESSUM_...` mit Name, ladungsfähiger Anschrift und E-Mail ausfüllen
- [ ] **Datenschutzerklärung:** unter `/datenschutz` lesen und prüfen, ob sie zum Betrieb passt
- [ ] **AVV mit dem Hoster:** netcup Customer Control Panel → Stammdaten → Auftragsverarbeitung
- [ ] **Google:** Nutzungsbedingungen akzeptieren. Für Maps ist Google selbst verantwortlich,
      ein AVV ist dafür nicht vorgesehen
- [ ] **Verzeichnis der Verarbeitungstätigkeiten** (Art. 30 DSGVO) anlegen
- [ ] **Schule:** Nutzung des Namens und der Schulkonten absprechen, bei Minderjährigen das Mindestalter klären
- [ ] **Spritgeld:** Fahrer dürfen höchstens die Fahrtkosten umlegen, kein Gewinn

## Übergabe

Beim Wechsel des Betreibers (zum Beispiel an das ATIW):

1. GitHub-Repository übertragen, Variables und Secrets prüfen
2. Zugang zu Server, Domain, Entra-App, Google-Projekt und Store-Konten übergeben
3. Neuen SSH-Schlüssel hinterlegen, alte aus `/root/.ssh/authorized_keys` entfernen
4. `IMPRESSUM_...` und `HOSTING` in `.env` ändern, dann `make up`
5. AVV mit dem Hoster im Namen des neuen Betreibers abschließen
6. Android-Keystore übergeben

## Wenn etwas nicht geht

| Problem | Lösung |
|---|---|
| Seite nicht erreichbar | `make status` und `make logs`. Stimmen `DOMAIN`, `BIND_IP` und der DNS-Eintrag? |
| Kein HTTPS | `DOMAIN` muss auf den Server zeigen, Ports 80 und 443 müssen offen sein |
| API startet nicht | `make logs`: meist fehlt `MICROSOFT_CLIENT_ID` oder `DEV_LOGIN` ist zusätzlich an |
| Änderung in `.env` wirkt nicht | `make up` ausführen, `make restart` reicht nicht |
| Microsoft meldet falsche Redirect-URI | Adresse in Entra genau wie im Browser eintragen |
| Speicherplatz knapp | `docker system prune` |
| `make update` fragt nach Passwort | privates Repository: auf dem Server einen Deploy-Key einrichten |
