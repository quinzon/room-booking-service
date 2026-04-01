CREATE TABLE users
(
    id            UUID PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT,
    role          TEXT NOT NULL,
    created_at    TIMESTAMPTZ
);

CREATE TABLE rooms
(
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT,
    capacity    INTEGER,
    created_at  TIMESTAMPTZ
);

CREATE TABLE schedules
(
    id           UUID PRIMARY KEY,
    room_id      UUID REFERENCES rooms (id) NOT NULL,
    days_of_week SMALLINT[]                 NOT NULL,
    start_time   TIME WITHOUT TIME ZONE     NOT NULL,
    end_time     TIME WITHOUT TIME ZONE     NOT NULL
);

CREATE TABLE slots
(
    id       UUID PRIMARY KEY,
    room_id  UUID REFERENCES rooms (id) NOT NULL,
    start_at TIMESTAMPTZ                NOT NULL,
    end_at   TIMESTAMPTZ                NOT NULL
);

CREATE TABLE bookings
(
    id              UUID PRIMARY KEY,
    slot_id         UUID NOT NULL REFERENCES slots (id),
    user_id         UUID NOT NULL REFERENCES users (id),
    status          TEXT NOT NULL,
    conference_link TEXT,
    created_at      TIMESTAMPTZ
);

CREATE INDEX schedules_room_id_idx
    ON schedules (room_id);

CREATE INDEX slots_room_id_start_at_idx
    ON slots (room_id, start_at, id);

CREATE INDEX bookings_slot_id_idx
    ON bookings (slot_id);

CREATE INDEX bookings_user_id_created_at_idx
    ON bookings (user_id, created_at DESC, id);

CREATE INDEX bookings_created_at_idx
    ON bookings (created_at DESC, id);
