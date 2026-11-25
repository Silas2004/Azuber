package domain

import "errors"

// Fachliche Fehler. Die HTTP-Schicht übersetzt sie in Statuscode und Anzeigetext (siehe respond.go).
var (
	ErrNotFound           = errors.New("not found")
	ErrVehicleNotFound    = errors.New("vehicle not found")
	ErrForbidden          = errors.New("forbidden")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrAccessDenied       = errors.New("email not allowed")
	ErrInvalidDisplayName = errors.New("invalid display name")
	ErrDisplayNameTaken   = errors.New("display name taken")
	ErrRideFull           = errors.New("ride is full")
	ErrOwnRide            = errors.New("cannot join own ride")
	ErrRideNotOpen        = errors.New("ride is cancelled or already departed")
	ErrAlreadyRequested   = errors.New("seat already requested")
	ErrAlreadyRated       = errors.New("ride already rated")
	ErrNotRateable        = errors.New("ride cannot be rated yet")
	ErrRoutingFailed      = errors.New("route could not be calculated")
)

// ValidationError: eine Eingabe ist ungültig. Field nennt das betroffene JSON-Feld,
// damit die App den Fehler direkt am Eingabefeld anzeigen kann.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

// Invalid erzeugt einen ValidationError.
func Invalid(field, msg string) error { return &ValidationError{Field: field, Message: msg} }
