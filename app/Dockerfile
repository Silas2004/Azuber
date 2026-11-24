# azuber Website (Expo Web Export, ausgeliefert über nginx)
FROM node:22-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .

# EXPO_PUBLIC_* werden beim Build ins Bundle eingebacken
ARG EXPO_PUBLIC_API_URL
ARG EXPO_PUBLIC_MS_CLIENT_ID
ARG EXPO_PUBLIC_MS_TENANT=organizations
ARG EXPO_PUBLIC_DEV_LOGIN=false
ENV EXPO_PUBLIC_API_URL=$EXPO_PUBLIC_API_URL \
    EXPO_PUBLIC_MS_CLIENT_ID=$EXPO_PUBLIC_MS_CLIENT_ID \
    EXPO_PUBLIC_MS_TENANT=$EXPO_PUBLIC_MS_TENANT \
    EXPO_PUBLIC_DEV_LOGIN=$EXPO_PUBLIC_DEV_LOGIN

RUN npx expo export --platform web --output-dir dist

FROM nginxinc/nginx-unprivileged:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
