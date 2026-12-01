
-- +goose Up

-- Necessária para utilizar igualdade de IDs em constraints GiST.
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- =====================================================
-- GARAGES
-- =====================================================

CREATE TABLE garages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code VARCHAR(6) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT garages_code_length
        CHECK (char_length(code) BETWEEN 1 AND 6),

    CONSTRAINT garages_id_garage_unique
        UNIQUE (id)
);

-- =====================================================
-- DRIVERS
-- =====================================================

CREATE TABLE drivers (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    registration VARCHAR(8) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    garage_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT drivers_registration_format
        CHECK (registration ~ '^[0-9]{1,8}$'),

    CONSTRAINT drivers_garage_fk
        FOREIGN KEY (garage_id)
        REFERENCES garages(id),

    CONSTRAINT drivers_id_garage_unique
        UNIQUE (id, garage_id)
);

CREATE INDEX idx_drivers_garage_id
    ON drivers(garage_id);

-- =====================================================
-- VEHICLES
-- =====================================================

CREATE TABLE vehicles (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    prefix VARCHAR(6) NOT NULL UNIQUE,
    garage_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT vehicles_prefix_length
        CHECK (char_length(prefix) BETWEEN 1 AND 6),

    CONSTRAINT vehicles_garage_fk
        FOREIGN KEY (garage_id)
        REFERENCES garages(id),

    CONSTRAINT vehicles_id_garage_unique
        UNIQUE (id, garage_id)
);

CREATE INDEX idx_vehicles_garage_id
    ON vehicles(garage_id);

-- =====================================================
-- TERMINALS
-- =====================================================

CREATE TABLE terminals (
    code CHAR(3) PRIMARY KEY,
    city VARCHAR(100) NOT NULL,
    timezone VARCHAR(60) NOT NULL,

    CONSTRAINT terminals_code_format
        CHECK (code ~ '^[A-Z]{3}$')
);

-- =====================================================
-- TRIPS
-- =====================================================

CREATE TABLE trips (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    external_id VARCHAR(12) NOT NULL UNIQUE,
    garage_id BIGINT NOT NULL,
    line_code VARCHAR(6) NOT NULL,

    origin_terminal_code CHAR(3) NOT NULL,
    destination_terminal_code CHAR(3) NOT NULL,

    departure_at TIMESTAMPTZ NOT NULL,
    expected_arrival_at TIMESTAMPTZ NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'scheduled',

    updated_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT trips_external_id_length
        CHECK (char_length(external_id) BETWEEN 1 AND 12),

    CONSTRAINT trips_line_code_length
        CHECK (char_length(line_code) BETWEEN 1 AND 6),

    CONSTRAINT trips_valid_status
        CHECK (status IN ('scheduled', 'cancelled')),

    CONSTRAINT trips_valid_period
        CHECK (expected_arrival_at > departure_at),

    CONSTRAINT trips_different_terminals
        CHECK (origin_terminal_code <> destination_terminal_code),

    CONSTRAINT trips_garage_fk
        FOREIGN KEY (garage_id)
        REFERENCES garages(id),

    CONSTRAINT trips_origin_terminal_fk
        FOREIGN KEY (origin_terminal_code)
        REFERENCES terminals(code),

    CONSTRAINT trips_destination_terminal_fk
        FOREIGN KEY (destination_terminal_code)
        REFERENCES terminals(code),

    CONSTRAINT trips_id_garage_unique
        UNIQUE (id, garage_id)
);

CREATE INDEX idx_trips_garage_departure
    ON trips(garage_id, departure_at);

CREATE INDEX idx_trips_origin_departure
    ON trips(origin_terminal_code, departure_at);

CREATE INDEX idx_trips_status
    ON trips(status);

-- =====================================================
-- ALLOCATIONS
-- =====================================================

CREATE TABLE allocations (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    trip_id BIGINT NOT NULL,
    garage_id BIGINT NOT NULL,
    driver_id BIGINT NOT NULL,
    vehicle_id BIGINT NOT NULL,

    -- Período ocupado pelo motorista, incluindo o descanso.
    driver_period TSTZRANGE NOT NULL,

    -- Período ocupado pelo veículo.
    vehicle_period TSTZRANGE NOT NULL,

    allocated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT allocations_trip_unique
        UNIQUE (trip_id),

    CONSTRAINT allocations_trip_garage_fk
        FOREIGN KEY (trip_id, garage_id)
        REFERENCES trips(id, garage_id),

    CONSTRAINT allocations_driver_garage_fk
        FOREIGN KEY (driver_id, garage_id)
        REFERENCES drivers(id, garage_id),

    CONSTRAINT allocations_vehicle_garage_fk
        FOREIGN KEY (vehicle_id, garage_id)
        REFERENCES vehicles(id, garage_id),

    CONSTRAINT allocations_driver_period_valid
        CHECK (
            NOT isempty(driver_period)
            AND NOT lower_inf(driver_period)
            AND NOT upper_inf(driver_period)
            AND lower_inc(driver_period)
            AND NOT upper_inc(driver_period)
        ),

    CONSTRAINT allocations_vehicle_period_valid
        CHECK (
            NOT isempty(vehicle_period)
            AND NOT lower_inf(vehicle_period)
            AND NOT upper_inf(vehicle_period)
            AND lower_inc(vehicle_period)
            AND NOT upper_inc(vehicle_period)
        ),

    -- Impede sobreposição de períodos para o mesmo motorista.
    CONSTRAINT allocations_driver_no_overlap
        EXCLUDE USING GIST (
            driver_id WITH =,
            driver_period WITH &&
        ),

    -- Impede sobreposição de períodos para o mesmo veículo.
    CONSTRAINT allocations_vehicle_no_overlap
        EXCLUDE USING GIST (
            vehicle_id WITH =,
            vehicle_period WITH &&
        )
);

CREATE INDEX idx_allocations_garage_id
    ON allocations(garage_id);

CREATE INDEX idx_allocations_driver_id
    ON allocations(driver_id);

CREATE INDEX idx_allocations_vehicle_id
    ON allocations(vehicle_id);


-- +goose Down

DROP TABLE IF EXISTS allocations;
DROP TABLE IF EXISTS trips;
DROP TABLE IF EXISTS terminals;
DROP TABLE IF EXISTS vehicles;
DROP TABLE IF EXISTS drivers;
DROP TABLE IF EXISTS garages;
