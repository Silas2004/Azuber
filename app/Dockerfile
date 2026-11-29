FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .

# Diese Werte werden beim Bauen fest in die Website geschrieben
ARG EXPO_PUBLIC_API_URL=/api/v1
ARG EXPO_PUBLIC_MS_CLIENT_ID
ARG EXPO_PUBLIC_MS_TENANT
ARG EXPO_PUBLIC_DEV_LOGIN
ARG EXPO_PUBLIC_IMPRESSUM_NAME
ARG EXPO_PUBLIC_IMPRESSUM_STRASSE
ARG EXPO_PUBLIC_IMPRESSUM_ORT
ARG EXPO_PUBLIC_IMPRESSUM_EMAIL
ARG EXPO_PUBLIC_HOSTING
RUN npx expo export --platform web --output-dir dist --max-workers 2

FROM caddy:2-alpine
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist /srv
