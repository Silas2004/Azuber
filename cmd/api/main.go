package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/Silas2004/Azuber/internal/adapter/oidc"
	"github.com/Silas2004/Azuber/internal/adapter/push"
	"github.com/Silas2004/Azuber/internal/adapter/routes"
	"github.com/Silas2004/Azuber/internal/config"
	httpapi "github.com/Silas2004/Azuber/internal/http"
	"github.com/Silas2004/Azuber/internal/repository/postgres"
	"github.com/Silas2004/Azuber/internal/service"
)

// main startet die azuber-API: Konfiguration laden, DB verbinden, HTTP-Server starten.
func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if os.Getenv("LOG_FORMAT") == "json" {
		log = slog.New(slog.NewJSONHandler(os.Stdout, nil)) // für Log-Sammler in Produktion
	}
	if err := run(log); err != nil {
		log.Error("startup", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	_ = godotenv.Load() // .env ist optional, in Produktion kommen die Variablen von außen
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// ctx endet bei Strg+C / SIGTERM, dann fährt der Server sauber herunter.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Datenbank verbinden. Open prüft die Verbindung sofort, damit Fehler beim Start auffallen.
	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	store := postgres.New(db)

	// Externe Adapter. Ohne Keys laufen Ersatzlösungen (nur Dev-Login bzw. feste Strecke).
	var verifier service.IDTokenVerifier
	if cfg.MicrosoftClientID != "" {
		ms, err := oidc.NewMicrosoft(ctx, cfg.MicrosoftTenantID, cfg.MicrosoftClientID, cfg.AllowedTenantIDs)
		if err != nil {
			return err
		}
		verifier = ms
	}
	var estimator routes.Estimator = routes.Fixed{Log: log}
	var places routes.Suggester = routes.Fixed{Log: log}
	if cfg.GoogleRoutesAPIKey != "" {
		google := routes.NewGoogle(cfg.GoogleRoutesAPIKey)
		// Strecken ändern sich selten: 24 h cachen spart Google-Kosten.
		estimator = routes.NewCached(google, 24*time.Hour, 5000)
		places = google
	}
	notifier := service.NewNotifier(store, push.NewExpo(cfg.ExpoAccessToken), log)

	handler := httpapi.NewRouter(httpapi.Deps{
		Log:            log,
		DB:             store,
		Auth:           service.NewAuth(store, verifier, cfg.AllowedEmailDomains),
		Users:          service.NewUsers(store, cfg.FuelPrices, notifier),
		Vehicles:       service.NewVehicles(store),
		Rides:          service.NewRides(store, estimator, notifier),
		Prices:         cfg.FuelPrices,
		Places:         places,
		CORSOrigins:    cfg.CORSOrigins,
		DevLogin:       cfg.DevLogin,
		ClientIPHeader: cfg.ClientIPHeader,
	})

	go cleanup(ctx, store, log)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second, // länger als middleware.Timeout (20 s)
		IdleTimeout:       120 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	log.Info("azuber api läuft", "port", cfg.Port)

	select {
	case err := <-serveErr:
		return err // z. B. Port belegt
	case <-ctx.Done():
	}

	// Herunterfahren: erst laufende Requests beenden lassen, dann noch ausstehende Pushes.
	log.Info("fahre herunter")
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Warn("shutdown", "err", err)
	}
	notifier.Wait()
	return nil
}

// NotificationRetention: Benachrichtigungen älter als das werden gelöscht.
const NotificationRetention = 90 * 24 * time.Hour

// cleanup löscht einmal pro Stunde abgelaufene Sessions und alte Benachrichtigungen.
func cleanup(ctx context.Context, store *postgres.Store, log *slog.Logger) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			now := time.Now()
			if n, err := store.DeleteExpiredSessions(ctx, now); err != nil {
				log.Error("session cleanup", "err", err)
			} else if n > 0 {
				log.Info("abgelaufene sessions gelöscht", "count", n)
			}
			if n, err := store.DeleteNotificationsBefore(ctx, now.Add(-NotificationRetention)); err != nil {
				log.Error("notification cleanup", "err", err)
			} else if n > 0 {
				log.Info("alte benachrichtigungen gelöscht", "count", n)
			}
		}
	}
}
