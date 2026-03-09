-- Swim Taxi Database Schema

CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    displayname VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS driving_dates (
    id SERIAL PRIMARY KEY,
    drive_date DATE UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS signups (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    driving_date_id INTEGER NOT NULL REFERENCES driving_dates(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, driving_date_id)
);

CREATE INDEX IF NOT EXISTS idx_signups_user_id ON signups(user_id);
CREATE INDEX IF NOT EXISTS idx_signups_driving_date_id ON signups(driving_date_id);
CREATE INDEX IF NOT EXISTS idx_driving_dates_drive_date ON driving_dates(drive_date);
