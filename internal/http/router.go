// Package httpapi enthält Router und Middleware. Handler und DTOs liegen je Ressource
// in eigenen Dateien (auth, me, vehicles, rides); Handler lesen nur die Eingabe, rufen den
// Service auf und wandeln das Ergebnis in DTOs um. Fachliche Prüfungen passieren im Service.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"

	"github.com/Silas2004/Azuber/internal/adapter/routes"
	"github.com/Silas2004/Azuber/internal/domain"
	"github.com/Silas2004/Azuber/internal/service"
)

// Pinger: alles, womit /healthz die Datenbank prüfen kann.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Deps sind alle Abhängigkeiten, die main für die HTTP-Schicht zusammenbaut.
type Deps struct {
	Log            *slog.Logger
	DB             Pinger
	Auth           *service.Auth
	Users          *service.Users
	Vehicles       *service.Vehicles
	Rides          *service.Rides
	Prices         domain.FuelPrices
	Places         routes.Suggester
	CORSOrigins    []string
	DevLogin       bool
	ClientIPHeader string
}

// Handler hält die Services für die Handler-Methoden.
type Handler struct {
	log      *slog.Logger
	auth     *service.Auth
	users    *service.Users
	vehicles *service.Vehicles
	rides    *service.Rides
	prices   domain.FuelPrices
	places   routes.Suggester
}

// NewRouter baut alle Routen und Middlewares der API.
func NewRouter(d Deps) http.Handler {
	h := &Handler{log: d.Log, auth: d.Auth, users: d.Users, vehicles: d.Vehicles,
		rides: d.Rides, prices: d.Prices, places: d.Places}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	// Client-IP fürs Rate Limit. Den Header glauben wir nur, wenn die Verbindung vom eigenen
	// Rechner oder aus dem internen Netz kommt (cloudflared, nginx, Docker). Wer die API
	// von außen direkt erreicht, kann ihn so nicht fälschen.
	if d.ClientIPHeader != "" {
		r.Use(middleware.ClientIPFromHeader(d.ClientIPHeader, trustedProxyNets...))
	} else {
		r.Use(middleware.ClientIPFromRemoteAddr)
	}
	r.Use(requestLog(d.Log), middleware.Recoverer)
	r.Use(middleware.Timeout(20 * time.Second))
	r.Use(securityHeaders)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: d.CORSOrigins, // Web-Version (Expo Web), Apps senden keinen Origin
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         600,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := d.DB.Ping(ctx); err != nil {
			http.Error(w, "db down", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	})

	// API-Doku: http://localhost:8080/docs
	r.Get("/docs", serveSwaggerUI)
	r.Get("/docs/openapi.yaml", serveSpec)

	r.Route("/api/v1", func(r chi.Router) {
		// Login: Limit pro IP. Nicht zu streng, weil eine ganze Schule hinter einer IP sitzen kann.
		r.With(httprate.LimitBy(20, time.Minute, byIP, limitJSON)).Group(func(r chi.Router) {
			r.Post("/auth/login", h.ok(h.login))
			if d.DevLogin {
				d.Log.Warn("DEV_LOGIN ist aktiv – niemals in Produktion verwenden!")
				r.Post("/auth/dev-login", h.ok(h.devLogin))
			}
		})

		// Alles Weitere nur mit gültiger Session.
		r.Group(func(r chi.Router) {
			r.Use(h.requireAuth)
			// Limits pro Nutzer statt pro IP, damit sich Leute im selben Netz nicht gegenseitig ausbremsen.
			r.Use(perUser(120))
			googleAPI := perUser(20) // jeder Aufruf kostet bei Google Geld
			// Anfragen und Stornieren schicken dem Fahrer je einen Push. Ein gemeinsamer Zähler für
			// beide, sonst ließe sich der Fahrer im Wechsel anfragen/stornieren zuspammen.
			seatRequests := perUser(10)

			r.Post("/auth/logout", h.noContent(h.logout))

			r.Get("/me", h.ok(h.getMe))
			r.Patch("/me", h.ok(h.patchMe))
			r.Delete("/me", h.noContent(h.deleteMe))
			r.Get("/me/stats", h.ok(h.stats))
			r.Get("/me/rides", h.ok(h.myRides))
			r.Post("/me/push-tokens", h.noContent(h.addPushToken))
			r.Delete("/me/push-tokens", h.noContent(h.removePushToken))
			r.Get("/me/notifications", h.ok(h.notifications))
			r.Post("/me/notifications/read", h.noContent(h.readNotifications))

			r.Get("/vehicles", h.ok(h.listVehicles))
			r.Post("/vehicles", h.created(h.createVehicle))
			r.Put("/vehicles/{id}", h.ok(h.updateVehicle))
			r.Delete("/vehicles/{id}", h.noContent(h.deleteVehicle))

			r.With(googleAPI).Get("/routes/estimate", h.ok(h.estimateRoute))
			r.Get("/costs/estimate", h.ok(h.costEstimate))
			// Wird beim Tippen aufgerufen (App wartet 300 ms nach dem letzten Zeichen), daher eigenes, höheres Limit.
			r.With(perUser(60)).Get("/places/autocomplete", h.ok(h.autocomplete))

			r.Get("/series", h.ok(h.listSeries))
			r.Put("/series/{id}", h.noContent(h.updateSeries))
			r.Delete("/series/{id}", h.noContent(h.endSeries)) // sagt alle kommenden Termine ab

			r.Get("/rides", h.ok(h.searchRides))
			r.With(googleAPI).Post("/rides", h.created(h.offerRide))
			r.Get("/rides/{id}", h.ok(h.getRide))
			r.Delete("/rides/{id}", h.noContent(h.rideAction(h.cancelRide))) // ?series=true sagt die ganze Serie ab
			r.Get("/rides/{id}/participants", h.ok(h.participants))
			r.With(seatRequests).Post("/rides/{id}/participants", h.noContent(h.rideAction(h.requestSeat)))
			r.With(seatRequests).Delete("/rides/{id}/participants/me", h.noContent(h.rideAction(h.leaveRide)))
			r.Put("/rides/{id}/participants/{userID}", h.noContent(h.decide))
			r.Post("/rides/{id}/rating", h.noContent(h.rate))
		})
	})
	return r
}

// trustedProxyNets: Loopback und private Netze, aus denen der Proxy verbindet.
var trustedProxyNets = []string{
	"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7",
}

// byIP: Schlüssel fürs Rate Limit (IPv6 wird auf /64 zusammengefasst).
func byIP(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

// perUser begrenzt auf n Anfragen pro Minute und Nutzer (nur hinter requireAuth verwenden).
func perUser(n int) func(http.Handler) http.Handler {
	return httprate.LimitBy(n, time.Minute, func(r *http.Request) (string, error) {
		return me(r).String(), nil
	}, limitJSON)
}

// limitJSON: 429 im selben JSON-Format wie alle anderen Fehler.
var limitJSON = httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusTooManyRequests, errorBody{"rate_limited", "Zu viele Anfragen. Bitte kurz warten.", ""})
})
