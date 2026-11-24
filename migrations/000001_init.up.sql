-- gen_random_uuid() ist erst ab PostgreSQL 13 eingebaut, davor kommt es aus pgcrypto.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    display_name  text        NOT NULL DEFAULT '',
    push_enabled  boolean     NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_display_name_uq ON users (lower(display_name)) WHERE display_name <> '';

CREATE TABLE external_logins (
    issuer   text NOT NULL,
    subject  text NOT NULL,
    user_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    email    text NOT NULL,
    PRIMARY KEY (issuer, subject)
);
CREATE INDEX external_logins_user_idx ON external_logins (user_id);

CREATE TABLE sessions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash    bytea       NOT NULL UNIQUE,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_used_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE push_tokens (
    token       text PRIMARY KEY,
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    platform    text        NOT NULL CHECK (platform IN ('ios', 'android', 'web')),
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX push_tokens_user_idx ON push_tokens (user_id);

CREATE TABLE vehicles (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id       uuid         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    color          text         NOT NULL DEFAULT '',
    seats          smallint     NOT NULL CHECK (seats BETWEEN 2 AND 9),
    fuel_type      text         NOT NULL CHECK (fuel_type IN ('benzin', 'diesel', 'elektro', 'hybrid', 'lpg')),
    consumption    numeric(4,1) NOT NULL CHECK (consumption > 0),
    created_at     timestamptz  NOT NULL DEFAULT now(),
    deleted_at     timestamptz  -- Soft Delete, weil alte Fahrten das Auto weiter referenzieren
);
CREATE INDEX vehicles_owner_idx ON vehicles (owner_id) WHERE deleted_at IS NULL;

CREATE TABLE routes (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    start               text        NOT NULL,
    start_detail        text        NOT NULL DEFAULT '',
    destination         text        NOT NULL,
    destination_detail  text        NOT NULL DEFAULT '',
    distance_m          integer     NOT NULL CHECK (distance_m > 0),
    duration_s          integer     NOT NULL CHECK (duration_s > 0),
    created_at          timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE series (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    route_id       uuid        NOT NULL REFERENCES routes (id),
    vehicle_id     uuid        NOT NULL REFERENCES vehicles (id) ON DELETE CASCADE, -- Konto löschen entfernt auch die Serien
    valid_from     date        NOT NULL,
    valid_until    date        NOT NULL,
    weekdays       smallint    NOT NULL CHECK (weekdays BETWEEN 1 AND 127), -- Bit 0 = Mo
    arrival_time   time        NOT NULL,
    seats_offered  smallint    NOT NULL CHECK (seats_offered >= 1),
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (valid_until >= valid_from)
);

CREATE TABLE rides (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    route_id       uuid        NOT NULL REFERENCES routes (id),
    vehicle_id     uuid        NOT NULL REFERENCES vehicles (id) ON DELETE CASCADE, -- Konto löschen entfernt auch die Fahrten
    series_id      uuid        REFERENCES series (id) ON DELETE SET NULL,
    departure_at   timestamptz NOT NULL,
    arrival_at     timestamptz NOT NULL,
    seats_offered  smallint    NOT NULL CHECK (seats_offered >= 1),
    status         text        NOT NULL DEFAULT 'geplant' CHECK (status IN ('geplant', 'abgesagt')),
    created_at     timestamptz NOT NULL DEFAULT now(),
    CHECK (arrival_at > departure_at)
);
CREATE INDEX rides_departure_idx ON rides (departure_at) WHERE status = 'geplant';
CREATE INDEX rides_vehicle_idx ON rides (vehicle_id);
CREATE INDEX rides_series_idx ON rides (series_id);
CREATE INDEX series_vehicle_idx ON series (vehicle_id);

CREATE TABLE participations (
    ride_id     uuid        NOT NULL REFERENCES rides (id) ON DELETE CASCADE,
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status      text        NOT NULL CHECK (status IN ('angefragt', 'bestaetigt', 'abgelehnt', 'storniert')),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (ride_id, user_id)
);
CREATE INDEX participations_user_idx ON participations (user_id);

CREATE TABLE ratings (
    ride_id     uuid        NOT NULL REFERENCES rides (id) ON DELETE CASCADE,
    rater_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    ratee_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    stars       smallint    NOT NULL CHECK (stars BETWEEN 1 AND 5),
    comment     text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (ride_id, rater_id)
);
CREATE INDEX ratings_ratee_idx ON ratings (ratee_id);

CREATE TABLE notifications (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind        text        NOT NULL,
    title       text        NOT NULL,
    body        text        NOT NULL,
    ride_id     uuid        REFERENCES rides (id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    read_at     timestamptz
);
CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC);
