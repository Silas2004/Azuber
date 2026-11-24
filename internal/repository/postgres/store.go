// Package postgres enthält alle SQL-Zugriffe. Services arbeiten nur über *Store.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // registriert den Treiber "pgx"
	"github.com/jmoiron/sqlx"

	"github.com/Silas2004/Azuber/internal/domain"
)

// Store kapselt die Datenbank. Innerhalb von InTx zeigt q auf die Transaktion,
// sonst direkt auf die Datenbank, damit dieselben Methoden in beiden Fällen gehen.
type Store struct {
	db *sqlx.DB
	q  sqlx.ExtContext // *sqlx.DB oder *sqlx.Tx
}

// Open öffnet den Verbindungspool und prüft (max. 5 s), ob die Datenbank erreichbar ist.
func Open(ctx context.Context, url string) (*sqlx.DB, error) {
	db, err := sqlx.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxIdleTime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("datenbank nicht erreichbar (Port 5432 im Netz gesperrt?): %w", err)
	}
	return db, nil
}

// New erstellt einen Store auf dem Verbindungspool.
func New(db *sqlx.DB) *Store { return &Store{db: db, q: db} }

// Ping prüft die Verbindung (für /healthz).
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// InTx führt fn in einer Transaktion aus: Fehler → Rollback, sonst Commit.
// Ist s schon eine Transaktion, läuft fn einfach darin mit.
func (s *Store) InTx(ctx context.Context, fn func(tx *Store) error) error {
	if _, ok := s.q.(*sqlx.Tx); ok {
		return fn(s)
	}
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(&Store{db: s.db, q: tx}); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// get liest genau eine Zeile in dst. Keine Zeile → ErrNotFound.
func (s *Store) get(ctx context.Context, dst any, query string, args ...any) error {
	err := sqlx.GetContext(ctx, s.q, dst, query, args...)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// sel liest beliebig viele Zeilen in einen Slice.
func (s *Store) sel(ctx context.Context, dst any, query string, args ...any) error {
	return sqlx.SelectContext(ctx, s.q, dst, query, args...)
}

// exec führt ein INSERT/UPDATE/DELETE aus und gibt die Anzahl betroffener Zeilen zurück.
func (s *Store) exec(ctx context.Context, query string, args ...any) (int64, error) {
	res, err := s.q.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// execOne erwartet genau eine betroffene Zeile, sonst ErrNotFound.
func (s *Store) execOne(ctx context.Context, query string, args ...any) error {
	n, err := s.exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// isUniqueViolation erkennt Postgres-Fehler 23505 (Unique-Constraint verletzt).
func isUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// likePattern baut "%text%" für ILIKE und maskiert %, _ und \ in der Eingabe.
func likePattern(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(strings.TrimSpace(s)) + "%"
}
