-- Swim Taxi Datenbankschema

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
    car_type VARCHAR(10) NOT NULL DEFAULT 'pkw',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, driving_date_id)
);

CREATE TABLE IF NOT EXISTS children (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS signup_children (
    id SERIAL PRIMARY KEY,
    signup_id INTEGER NOT NULL REFERENCES signups(id) ON DELETE CASCADE,
    child_id INTEGER NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(signup_id, child_id)
);

CREATE INDEX IF NOT EXISTS idx_signups_user_id ON signups(user_id);
CREATE INDEX IF NOT EXISTS idx_signups_driving_date_id ON signups(driving_date_id);
CREATE INDEX IF NOT EXISTS idx_driving_dates_drive_date ON driving_dates(drive_date);
CREATE INDEX IF NOT EXISTS idx_children_parent_user_id ON children(parent_user_id);
CREATE INDEX IF NOT EXISTS idx_signup_children_signup_id ON signup_children(signup_id);
CREATE INDEX IF NOT EXISTS idx_signup_children_child_id ON signup_children(child_id);
