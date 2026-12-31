-- 003_poli_and_doctors.sql
-- Polyclinics (Poli) and Doctors tables

CREATE TABLE IF NOT EXISTS polis (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(120) NOT NULL UNIQUE,
    slug VARCHAR(140) NOT NULL UNIQUE,
    description TEXT,
    icon VARCHAR(255),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS doctors (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    gender VARCHAR(10) NOT NULL DEFAULT 'male',
    specialization VARCHAR(150) NOT NULL,
    photo VARCHAR(500),
    poli_id BIGINT NOT NULL REFERENCES polis(id) ON UPDATE CASCADE ON DELETE RESTRICT,
    schedule VARCHAR(255),
    bio TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_doctors_poli_id ON doctors(poli_id);
