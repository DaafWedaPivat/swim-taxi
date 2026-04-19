-- Swim Taxi Datenbankschema (MariaDB/MySQL)

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    displayname VARCHAR(100) NOT NULL,
    color VARCHAR(7) NULL,
    email VARCHAR(255) NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS driving_dates (
    id INT AUTO_INCREMENT PRIMARY KEY,
    drive_date DATE UNIQUE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS signups (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    driving_date_id INT NOT NULL,
    car_type VARCHAR(10) NOT NULL DEFAULT 'pkw',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY unique_user_date (user_id, driving_date_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (driving_date_id) REFERENCES driving_dates(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS children (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    parent_user_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (parent_user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS signup_children (
    id INT AUTO_INCREMENT PRIMARY KEY,
    signup_id INT NOT NULL,
    child_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY unique_signup_child (signup_id, child_id),
    FOREIGN KEY (signup_id) REFERENCES signups(id) ON DELETE CASCADE,
    FOREIGN KEY (child_id) REFERENCES children(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS school_years (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(20) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS messages (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_signups_user_id ON signups(user_id);
CREATE INDEX IF NOT EXISTS idx_signups_driving_date_id ON signups(driving_date_id);
CREATE INDEX IF NOT EXISTS idx_driving_dates_drive_date ON driving_dates(drive_date);
CREATE INDEX IF NOT EXISTS idx_children_parent_user_id ON children(parent_user_id);
CREATE INDEX IF NOT EXISTS idx_signup_children_signup_id ON signup_children(signup_id);
CREATE INDEX IF NOT EXISTS idx_signup_children_child_id ON signup_children(child_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_color ON users(color);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at);
