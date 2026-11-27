CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    room_number VARCHAR(20) NOT NULL,
    floor INTEGER NOT NULL,

    room_type VARCHAR(30) NOT NULL
        CHECK (room_type IN ('STANDARD', 'DELUXE', 'SUITE')),

    capacity INTEGER NOT NULL
        CHECK (capacity > 0),

    price_per_night NUMERIC(10, 2) NOT NULL
        CHECK (price_per_night >= 0),

    status VARCHAR(20) NOT NULL DEFAULT 'AVAILABLE'
        CHECK (status IN ('AVAILABLE', 'OCCUPIED', 'MAINTENANCE', 'CLEANING')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_room_number UNIQUE (room_number),
    CONSTRAINT valid_floor CHECK (floor >= 0)
);

CREATE INDEX idx_rooms_status ON rooms(status);
CREATE INDEX idx_rooms_room_type ON rooms(room_type);
CREATE INDEX idx_rooms_floor ON rooms(floor);
