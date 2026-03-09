# 🏊 Swim Taxi

A web application to organize a swim club driving service. Children of the swim club need to get to a swimming pool 50 km away every Monday, and two parents need to drive them. This tool lets parents sign up for driving dates, view an upcoming calendar, and get notified about unfilled slots.

---

## Features

- **User Accounts** — Register and log in with a username, display name, and bcrypt-hashed password
- **Calendar View** — See all upcoming Mondays; each requires 2 parent drivers
  - 🟢 Green — fully filled (2/2)
  - 🟡 Yellow/Orange — partially filled (1/2)
  - 🔴 Red — empty (0/2)
- **Sign Up / Withdraw** — Parents can volunteer for a date or remove themselves
- **Insights Dashboard** — Leaderboard showing how many times each parent has driven
- **Alerts Banner** — Prominent warning when upcoming Mondays need more drivers

---

## Tech Stack

| Layer     | Technology               |
|-----------|--------------------------|
| Frontend  | HTML + CSS + Vanilla JS  |
| Backend   | Go (stdlib `net/http`)   |
| Database  | PostgreSQL               |
| Auth      | Cookie-based sessions    |
| Passwords | bcrypt                   |

---

## Project Structure

```
swim-taxi/
├── main.go              # Entry point, server setup, routing
├── handlers.go          # HTTP handler functions
├── models.go            # DB models and queries
├── middleware.go        # Auth middleware
├── sessions.go          # In-memory session management
├── schema.sql           # PostgreSQL schema (reference)
├── go.mod / go.sum      # Go module files
├── Dockerfile           # Multi-stage Docker build
├── docker-compose.yml   # PostgreSQL + app stack
└── static/
    ├── index.html       # Login page
    ├── register.html    # Registration page
    ├── calendar.html    # Calendar view
    ├── insights.html    # Insights / leaderboard
    ├── style.css        # All styling
    └── js/
        └── app.js       # Shared frontend utilities
```

---

## Quick Start with Docker Compose

The easiest way to run Swim Taxi locally:

```bash
# Clone the repo
git clone https://github.com/DaafWedaPivat/swim-taxi.git
cd swim-taxi

# Start the full stack (PostgreSQL + Go app)
docker compose up --build
```

Open your browser at **http://localhost:8080**.

To stop:
```bash
docker compose down
```

To reset the database:
```bash
docker compose down -v   # removes the pgdata volume
```

---

## Manual Setup (without Docker)

### Prerequisites

- Go 1.21+
- PostgreSQL 14+

### 1. Create the database

```sql
CREATE USER swimtaxi WITH PASSWORD 'swimtaxi';
CREATE DATABASE swimtaxi OWNER swimtaxi;
```

Or apply the schema manually:
```bash
psql -U swimtaxi -d swimtaxi -f schema.sql
```

> The Go app auto-applies the schema on startup via `CREATE TABLE IF NOT EXISTS`, so you only need an empty database.

### 2. Configure environment variables

| Variable      | Default     | Description              |
|---------------|-------------|--------------------------|
| `DB_HOST`     | `localhost` | PostgreSQL host          |
| `DB_PORT`     | `5432`      | PostgreSQL port          |
| `DB_USER`     | `swimtaxi`  | Database user            |
| `DB_PASSWORD` | `swimtaxi`  | Database password        |
| `DB_NAME`     | `swimtaxi`  | Database name            |
| `PORT`        | `8080`      | HTTP server port         |
| `DATABASE_URL`| *(unset)*   | Full DSN (overrides above) |

### 3. Run the app

```bash
go run .
```

The server starts at **http://localhost:8080**.

---

## API Reference

All protected endpoints require a valid `session` cookie (set on login/register).

| Method   | Path                      | Auth | Description                          |
|----------|---------------------------|------|--------------------------------------|
| `POST`   | `/api/register`           | No   | Register a new user                  |
| `POST`   | `/api/login`              | No   | Login, receive session cookie        |
| `POST`   | `/api/logout`             | No   | Logout, clear session cookie         |
| `GET`    | `/api/me`                 | Yes  | Get current user info                |
| `GET`    | `/api/calendar?month=YYYY-MM` | Yes | Get all Mondays + signups for month |
| `POST`   | `/api/signup`             | Yes  | Sign up for a driving date           |
| `DELETE` | `/api/signup`             | Yes  | Remove signup from a driving date    |
| `GET`    | `/api/insights`           | Yes  | Get drive counts per user            |
| `GET`    | `/api/alerts`             | Yes  | Get upcoming unfilled Mondays        |

---

## Database Schema

```sql
users (id, username UNIQUE, displayname, password_hash, created_at)
driving_dates (id, drive_date DATE UNIQUE, created_at)
signups (id, user_id FK, driving_date_id FK, created_at, UNIQUE(user_id, driving_date_id))
```

---

## Development Notes

- Sessions are stored **in memory** — they reset when the server restarts. For production, use a Redis or DB-backed session store.
- Monday driving dates are auto-generated for the viewed month on first access.
- Each Monday allows a maximum of **2 drivers**.
- The alerts banner appears whenever there are upcoming Mondays (within 8 weeks) with fewer than 2 drivers signed up.
