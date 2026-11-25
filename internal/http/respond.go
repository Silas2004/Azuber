package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Silas2004/Azuber/internal/domain"
)

// ---------- Handler-Adapter ----------
//
// Handler geben nur (Antwort, Fehler) zurück. Das Schreiben von JSON,
// Statuscodes und Fehlern passiert zentral hier, nicht in jedem Handler.

type (
	endpoint func(r *http.Request) (any, error)
	action   func(r *http.Request) error
)

func (h *Handler) ok(fn endpoint) http.HandlerFunc      { return h.respond(http.StatusOK, fn) }
func (h *Handler) created(fn endpoint) http.HandlerFunc { return h.respond(http.StatusCreated, fn) }

func (h *Handler) respond(status int, fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := fn(r)
		if err != nil {
			writeError(w, r, h.log, err)
			return
		}
		writeJSON(w, status, v)
	}
}

// noContent antwortet mit 204, wenn die Aktion klappt.
func (h *Handler) noContent(fn action) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(r); err != nil {
			writeError(w, r, h.log, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ---------- Ein- und Ausgabe ----------

// writeJSON schreibt v als JSON mit Statuscode.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// decode liest den JSON-Body (max. 1 MB). Unbekannte Felder sind ein Fehler, damit Tippfehler auffallen.
func decode[T any](r *http.Request) (T, error) {
	var v T
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, domain.Invalid("body", "Ungültiges JSON: "+err.Error())
	}
	return v, nil
}

// uuidParam liest eine UUID aus dem Pfad. Ungültige IDs behandeln wir wie "nicht gefunden".
func uuidParam(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		return uuid.Nil, domain.ErrNotFound
	}
	return id, nil
}

// mapSlice wandelt eine Liste von Domain-Objekten in DTOs um (nie nil, damit JSON [] statt null liefert).
func mapSlice[T, U any](in []T, fn func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

// ---------- Fehler ----------

type errorBody struct {
	Error   string `json:"error"`   // Fehlercode
	Message string `json:"message"` // Anzeigetext
	Field   string `json:"field,omitempty"`
}

type errorMapping struct {
	err    error
	status int
	code   string
	msg    string
}

// errorTable wird einmal angelegt und nicht bei jedem Fehler neu gebaut.
var errorTable = []errorMapping{
	{domain.ErrNotFound, 404, "not_found", "Nicht gefunden."},
	{domain.ErrVehicleNotFound, 422, "vehicle_not_found", "Fahrzeug nicht gefunden."},
	{domain.ErrForbidden, 403, "forbidden", "Dafür fehlt dir die Berechtigung."},
	{domain.ErrUnauthorized, 401, "unauthorized", "Bitte melde dich an."},
	{domain.ErrAccessDenied, 403, "access_denied", "Mit diesem Konto ist azuber nicht freigeschaltet."},
	{domain.ErrInvalidDisplayName, 400, "invalid_display_name", "3 bis 20 Zeichen: Buchstaben, Zahlen, _ und ."},
	{domain.ErrDisplayNameTaken, 409, "display_name_taken", "Der Name ist schon vergeben."},
	{domain.ErrRideFull, 409, "ride_full", "Die Fahrt ist leider schon voll."},
	{domain.ErrOwnRide, 409, "own_ride", "Bei deiner eigenen Fahrt kannst du nicht mitfahren."},
	{domain.ErrRideNotOpen, 409, "ride_not_open", "Die Fahrt ist abgesagt oder schon losgefahren."},
	{domain.ErrAlreadyRequested, 409, "already_requested", "Du hast für diese Fahrt schon angefragt."},
	{domain.ErrAlreadyRated, 409, "already_rated", "Du hast diese Fahrt schon bewertet."},
	{domain.ErrNotRateable, 409, "not_rateable", "Bewerten geht erst nach einer bestätigten Mitfahrt."},
	{domain.ErrRoutingFailed, 502, "routing_failed", "Die Strecke konnte nicht berechnet werden. Prüfe Start und Ziel."},
}

// writeError übersetzt einen Fehler in eine JSON-Antwort. Unbekannte Fehler werden geloggt
// und als 500 ohne Details beantwortet, damit keine Interna nach außen gehen.
func writeError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	var ve *domain.ValidationError
	if errors.As(err, &ve) {
		writeJSON(w, http.StatusBadRequest, errorBody{"validation", ve.Message, ve.Field})
		return
	}
	for _, m := range errorTable {
		if errors.Is(err, m.err) {
			if m.status >= 500 {
				log.Warn("upstream", "err", err, "path", r.URL.Path)
			}
			writeJSON(w, m.status, errorBody{Error: m.code, Message: m.msg})
			return
		}
	}
	log.Error("internal error", "err", err, "method", r.Method, "path", r.URL.Path)
	writeJSON(w, http.StatusInternalServerError, errorBody{"internal", "Da ist etwas schiefgelaufen.", ""})
}

// ---------- Einheiten ----------

// km, minutes, round1: Einheiten für die Anzeige (DB speichert Meter und Sekunden).
func km(meters int) float64    { return round1(float64(meters) / 1000) }
func minutes(secs int) int     { return int(math.Round(float64(secs) / 60)) }
func round1(v float64) float64 { return math.Round(v*10) / 10 }

// ptr liefert einen Zeiger auf v, wenn valid, sonst nil (JSON: null).
func ptr[T any](v T, valid bool) *T {
	if !valid {
		return nil
	}
	return &v
}
