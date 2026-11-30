# azuber

Mitfahrbörse für Azubis und Studierende: Fahrten anbieten, Plätze anfragen, Spritgeld teilen.

- **API** in Go, Daten in PostgreSQL
- **Website und App** in React Native (Expo)
- **Anmeldung** über Microsoft (Entra ID), beschränkbar auf den eigenen Mandanten

Betrieben mit Docker Compose. Ein Server mit 2 GB RAM reicht.

## Lizenz

[Azuber-Lizenz 1.0](LICENSE), © 2026 Silas Timmermann und Maximilian Schwarzenberg.

Der Quellcode darf frei genutzt, verändert, weitergegeben und betrieben werden, auch gewerblich.
Weitergaben stehen unter derselben Lizenz. Es ist keine Open-Source-Lizenz, denn
**keine Nutzungsrechte** haben:

- die ATIW gGmbH einschließlich ATIW Berufskolleg
- Siemens Energy Professional Education (SEPE), auch als Omterra oder unter einer Nachfolgemarke
- deren Rechtsnachfolger und alle, die in ihrem Auftrag oder für sie handeln

Ausnahmen (private Nutzung, Bewertung der Projektarbeit) und alle Bedingungen regelt
allein der [Lizenztext](LICENSE).

## Inhalt

1. [Server einrichten](#server-einrichten)
2. [Alltag](#alltag)
3. [Microsoft-Anmeldung](#microsoft-anmeldung)
4. [Google Maps](#google-maps)
5. [Testen ohne Microsoft](#testen-ohne-microsoft)
6. [Apps](#apps)
7. [Entwicklung](#entwicklung)
8. [Rechtliches](#rechtliches)
9. [Betreiberwechsel](#betreiberwechsel)
10. [Wenn etwas nicht geht](#wenn-etwas-nicht-geht)

## Server einrichten

Gebraucht werden ein Server mit **Debian 13**, eine Domain bei Cloudflare (Free reicht)
und ein SSH-Schlüssel.

**1. Cloudflare Tunnel:** Im Cloudflare-Dashboard unter **Zero Trust → Netzwerke → Tunnel**
einen Tunnel vom Typ *Cloudflared* anlegen und den Token kopieren (die lange Zeichenfolge im
angezeigten Befehl). Als öffentlichen Hostnamen die Domain mit Dienst `http://web:80` eintragen,
den DNS-Eintrag legt Cloudflare dabei selbst an. Web Analytics und Rocket Loader ausgeschaltet
lassen, „Immer HTTPS verwenden“ einschalten.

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

Das installiert Docker, richtet 2 GB Swap, die Firewall (von außen nur SSH), automatische
Sicherheitsupdates und ein tägliches Backup ein. Danach gibt es kein Passwort mehr, die Anmeldung
geht nur mit SSH-Schlüssel. Geht der Schlüssel verloren, hilft nur das Rettungssystem des Hosters.

**4. Einstellungen eintragen:**

```sh
make env
nano .env
```

| Einstellung | Wert |
|---|---|
| `COMPOSE_PROFILES` | `tunnel` |
| `TUNNEL_TOKEN` | der Token aus Schritt 1 |
| `MICROSOFT_CLIENT_ID`, `MICROSOFT_TENANT_ID` | siehe [Microsoft-Anmeldung](#microsoft-anmeldung) |
| `IMPRESSUM_...` | Name, Anschrift und E-Mail des Betreibers |
| `GOOGLE_ROUTES_API_KEY` | siehe [Google Maps](#google-maps) |

**5. Starten:**

```sh
make up
```

Der erste Start dauert einige Minuten. Danach läuft die Seite unter `https://` deiner Domain.

**Ohne Tunnel:** `COMPOSE_PROFILES` leer lassen, `DOMAIN=deine-domain.de` und `BIND_IP=0.0.0.0`
setzen und beim DNS-Anbieter einen `A`-Eintrag auf den Server anlegen. Caddy holt dann selbst
ein HTTPS-Zertifikat. In diesem Fall Cloudflare aus der Datenschutzerklärung streichen.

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

- **Nur der eigene Mandant** (empfohlen): in Entra nur Konten aus diesem Verzeichnis zulassen,
  `MICROSOFT_TENANT_ID` = Mandanten-ID, `MICROSOFT_ALLOWED_TENANT_IDS` leer.
- **Mehrere Mandanten:** in Entra Konten aus anderen Organisationen zulassen,
  `MICROSOFT_TENANT_ID=organizations` und die erlaubten Mandanten-IDs mit Komma getrennt in
  `MICROSOFT_ALLOWED_TENANT_IDS`.

Sollen nur bestimmte Personen hinein (zum Beispiel beim Testen): im Mandanten unter
**Unternehmensanwendungen → die App → Eigenschaften** „Zuweisung erforderlich“ einschalten
und die Personen unter **Benutzer und Gruppen** eintragen.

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
COMPOSE_PROFILES=
DOMAIN=:80
BIND_IP=127.0.0.1
DEV_LOGIN=true
MICROSOFT_CLIENT_ID=
```

Nach `make up` vom eigenen Rechner eine SSH-Verbindung öffnen und `http://localhost:8080` aufrufen:

```sh
ssh -L 8080:127.0.0.1:80 root@SERVER-IP
```

## Apps

GitHub Actions baut die Android- und iOS-App, gestartet über **Actions → Apps → Run workflow**.
Die Dateien hängen danach am Lauf zum Herunterladen.

Ein Tag baut ebenfalls und legt die Dateien dauerhaft unter **Releases** ab:

```sh
git tag v1.0.0
git push origin v1.0.0
```

Die Android-App läuft auf Handys und Tablets (ARM), nicht auf x86-Emulatoren.

Bei privaten Repositories zählen macOS-Minuten zehnfach, der Build läuft deshalb nicht bei jedem Push.

### Einstellungen

In GitHub unter **Settings → Secrets and variables → Actions**.

**Variables** (wie in der `.env`): `DOMAIN`, `MICROSOFT_CLIENT_ID`, `MICROSOFT_TENANT_ID`,
`IMPRESSUM_NAME`, `IMPRESSUM_STRASSE`, `IMPRESSUM_ORT`, `IMPRESSUM_EMAIL`, `HOSTING`,
`EXPO_PROJECT_ID` (siehe [Push-Nachrichten](#push-nachrichten))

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

### Push-Nachrichten

Neue Anfragen, Zusagen und Absagen kommen in der App als Push-Nachricht an. Im Browser zeigt sie
die Glocke. Einmalig einzurichten:

1. Kostenloses Konto auf [expo.dev](https://expo.dev), dort ein Projekt `azuber` anlegen.
   Die **Project ID** in GitHub als Variable `EXPO_PROJECT_ID` eintragen.
2. **Android:** In der [Firebase Console](https://console.firebase.google.com) ein Projekt mit
   einer Android-App `de.azuber.azuber` anlegen. Die `google-services.json` vollständig als Secret
   `GOOGLE_SERVICES_JSON` speichern. Unter Projekteinstellungen → Dienstkonten einen Schlüssel
   erzeugen und bei Expo unter **Credentials → Android → FCM V1** hochladen.
3. **iOS:** Mit dem Apple-Entwicklerkonto einen APNs-Schlüssel erstellen und bei Expo unter
   **Credentials → iOS** hochladen. Push geht nur mit einer signierten IPA.
4. Apps neu bauen.

Ist bei Expo „Enhanced Security for Push Notifications“ aktiv, den Token als `EXPO_ACCESS_TOKEN`
in die `.env` auf dem Server schreiben.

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
docker-compose.yml    db, migrate, api, web, tunnel
Makefile              alle Befehle
```

Eine Anfrage läuft von `http` über `service` nach `repository`.
Neue Funktionen: Route in `router.go`, Handler, Logik im Service, SQL im Repository,
Doku in `internal/http/docs/openapi.yaml`. Geldbeträge sind immer Cent, Zeiten deutsche Zeit.

Tabellen ändern: neue Dateien `migrations/000003_name.up.sql` und `.down.sql` anlegen.

## Rechtliches

Ohne `IMPRESSUM_NAME` steht auf beiden Seiten nur der Hinweis, dass azuber der Vorstellung dient.
Das passt nur, solange außer dem Betreiber niemand die Seite nutzt. Sobald andere sie nutzen,
ist Folgendes nötig (keine Rechtsberatung):

- [ ] **Impressum:** `IMPRESSUM_...` mit Name, ladungsfähiger Anschrift und E-Mail ausfüllen
- [ ] **Datenschutzerklärung:** unter `/datenschutz` lesen und prüfen, ob sie zum Betrieb passt
- [ ] **AVV mit dem Hoster:** netcup Customer Control Panel → Stammdaten → Auftragsverarbeitung
- [ ] **Cloudflare und Expo:** Beide verarbeiten Daten im Auftrag. Die Verträge dazu (DPA) prüfen
      und ablegen
- [ ] **Google:** Nutzungsbedingungen akzeptieren. Für Maps ist Google selbst verantwortlich,
      ein AVV ist dafür nicht vorgesehen
- [ ] **Verzeichnis der Verarbeitungstätigkeiten** (Art. 30 DSGVO) anlegen
- [ ] **Minderjährige:** Mindestalter klären
- [ ] **Spritgeld:** Fahrer dürfen höchstens die Fahrtkosten umlegen, kein Gewinn

## Betreiberwechsel

Übernimmt jemand anderes den Betrieb (siehe [Lizenz](#lizenz)):

1. GitHub-Repository übertragen, Variables und Secrets prüfen
2. Zugang zu Server, Cloudflare, Entra-App, Google, Firebase, Expo und Store-Konten übergeben
3. Neuen SSH-Schlüssel hinterlegen, alte aus `/root/.ssh/authorized_keys` entfernen
4. `IMPRESSUM_...` und `HOSTING` in `.env` ändern, dann `make up`
5. AVV mit dem Hoster im Namen des neuen Betreibers abschließen
6. Android-Keystore übergeben

## Wenn etwas nicht geht

| Problem | Lösung |
|---|---|
| Seite nicht erreichbar | `make status` und `make logs`. Ist der Tunnel in Cloudflare „Healthy“? |
| Fehler 502 über den Tunnel | Dienst im Tunnel muss `http://web:80` sein, `DOMAIN=:80` |
| Kein HTTPS ohne Tunnel | `DOMAIN` muss auf den Server zeigen, `BIND_IP=0.0.0.0` |
| API startet nicht | `make logs`: meist fehlt `MICROSOFT_CLIENT_ID` oder `DEV_LOGIN` ist zusätzlich an |
| Änderung in `.env` wirkt nicht | `make up` ausführen, `make restart` reicht nicht |
| Microsoft meldet falsche Redirect-URI | Adresse in Entra genau wie im Browser eintragen |
| Speicherplatz knapp | `docker system prune` |
| `make update` fragt nach Passwort | privates Repository: auf dem Server einen Deploy-Key einrichten |
