# azuber App

Expo (React Native) + NativeWind, ein Code für Web, Tablet und Handy. Das Design stammt aus dem Figma „azuber-Designkonzept“, die Daten aus der Go-API im Ordner darüber.

## Starten

Voraussetzung: Node.js 20 oder neuer.

```bash
cd app
npm install
npx expo install --fix   # gleicht die Paketversionen an das installierte Expo SDK an
cp .env.example .env     # Werte eintragen, siehe unten
npm run web              # oder: npm run android / npm run ios
```

Das Backend muss laufen (`make run` im Hauptordner). `CORS_ORIGINS` muss `http://localhost:8081` enthalten, das ist der Standard.

## .env

| Variable | Wert |
|---|---|
| `EXPO_PUBLIC_API_URL` | z. B. `http://localhost:8080/api/v1`. Auf dem Handy die LAN-IP des Rechners statt `localhost` |
| `EXPO_PUBLIC_MS_CLIENT_ID` | dieselbe Client-ID wie `MICROSOFT_CLIENT_ID` im Backend |
| `EXPO_PUBLIC_MS_TENANT` | `organizations` oder die Tenant-ID |
| `EXPO_PUBLIC_DEV_LOGIN` | `true` zeigt den Demo-Login (Backend braucht `DEV_LOGIN=true`) |

## Entra-App-Registrierung

Unter **Authentifizierung** diese Redirect-URIs eintragen:

- Plattform **Single-Page-Anwendung**: `http://localhost:8081` (und später die echte Web-Domain)
- Plattform **Mobile und Desktop**: `azuber://`

Ein Client Secret braucht die App nicht (PKCE). In Expo Go lautet die Redirect-URI `exp://…`. Für den Microsoft-Login auf dem Handy deshalb einen Development Build verwenden (`npx expo run:android`).

## Aufbau

```
app/              Routen (expo-router)
  login.tsx       Anmelden
  (main)/         Übersicht, Fahrt finden, Meine Fahrten, Mein Fahrzeug
src/
  api.ts          fetch + Typen + useApi()
  auth.tsx        Session-Token (SecureStore bzw. localStorage)
  components/     Shell (Sidebar/Header), RideCard, SearchBox, ui (Buttons, Felder, Dialog)
  dialogs/        Fahrtdetails, Fahrt anbieten, Fahrzeug, Profil, Rechner, Bewertung, Benachrichtigungen, Hilfe
```

Ab 1024 px Breite gibt es eine Sidebar, darunter einen Header mit Menü.

Nach jeder Änderung über einen Dialog laden alle Listen neu (`refresh()`). Einen Cache gibt es bewusst nicht.

## Impressum und Datenschutz

Seiten `/impressum` und `/datenschutz`, auch ohne Login erreichbar. Vor dem Livegang die Platzhalter in `src/legal.ts` ausfüllen.

## Bewusst weggelassen

- Chat/Nachrichten
- Google- und E-Mail-Login aus dem Figma: Das Backend kann nur Microsoft
- Kartenansicht: Stattdessen gibt es „In Maps öffnen“
- Feld „Marke & Modell“: Das Backend speichert es nicht
- Push-Benachrichtigungen: Die Glocke in der App funktioniert, Push-Tokens werden noch nicht registriert
