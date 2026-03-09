# Swim Taxi 🏊🚗

**Fahrdienst-Verwaltung für Schwimmvereine** — Eine Web-App für Eltern, die ihre Kinder jeden Montag zum 50 km entfernten Schwimmbad fahren müssen.

## Funktionen

- **Fahrdienst-Kalender** — Alle Montage auf einen Blick, Fahrer anmelden/abmelden
- **Fahrzeugtyp** — PKW (4 Plätze) oder Bus (8 Plätze) auswählen
- **Kinder-Verwaltung** — Eigene Kinder pflegen, werden automatisch zur Fahrt hinzugefügt
- **Dynamische Kapazitätsberechnung** — Zeigt ob genug Plätze für alle Kinder vorhanden sind
- **Einsichten** — Fahrdienst-Statistik und Rangliste
- **Warnmeldungen** — Hinweis wenn Kapazität für bevorstehende Montage fehlt

## Technologie

- **Backend:** Go (net/http, PostgreSQL)
- **Frontend:** HTML, CSS, Vanilla JavaScript
- **Datenbank:** PostgreSQL 16
- **Container:** Docker & Docker Compose

## Schnellstart mit Docker

```bash
# Repository klonen
git clone https://github.com/DaafWedaPivat/swim-taxi.git
cd swim-taxi

# App starten
docker compose up --build

# App öffnen
open http://localhost:8080
```

## Lokale Entwicklung

### Voraussetzungen

- Go 1.21+
- PostgreSQL 16+

### Datenbank einrichten

```bash
# PostgreSQL starten (mit Docker)
docker run -d \
  --name swimtaxi-db \
  -e POSTGRES_USER=swimtaxi \
  -e POSTGRES_PASSWORD=swimtaxi \
  -e POSTGRES_DB=swimtaxi \
  -p 5432:5432 \
  postgres:16-alpine
```

### Server starten

```bash
# Abhängigkeiten installieren
go mod download

# Server starten
DB_HOST=localhost DB_USER=swimtaxi DB_PASSWORD=swimtaxi DB_NAME=swimtaxi go run .
```

App ist unter `http://localhost:8080` erreichbar.

## Umgebungsvariablen

| Variable        | Standard    | Beschreibung                          |
|-----------------|-------------|---------------------------------------|
| `DB_HOST`       | `localhost` | Datenbankserver                       |
| `DB_PORT`       | `5432`      | Datenbankport                         |
| `DB_USER`       | `swimtaxi`  | Datenbankbenutzer                     |
| `DB_PASSWORD`   | `swimtaxi`  | Datenbankpasswort                     |
| `DB_NAME`       | `swimtaxi`  | Datenbankname                         |
| `DATABASE_URL`  | —           | Vollständige PostgreSQL-DSN (optional)|
| `PORT`          | `8080`      | Server-Port                           |
| `COOKIE_SECURE` | `false`     | `true` für HTTPS-Produktion           |

## Datenbankschema

```sql
-- Benutzer (Eltern)
users: id, username, displayname, password_hash, created_at

-- Fahrdaten (Montage)
driving_dates: id, drive_date, created_at

-- Anmeldungen
signups: id, user_id, driving_date_id, car_type, created_at

-- Kinder
children: id, name, parent_user_id, created_at

-- Kinder pro Anmeldung
signup_children: id, signup_id, child_id, created_at
```

## API-Endpunkte

| Methode | Pfad                    | Beschreibung                          |
|---------|-------------------------|---------------------------------------|
| POST    | `/api/register`         | Benutzer registrieren                 |
| POST    | `/api/login`            | Anmelden                              |
| POST    | `/api/logout`           | Abmelden                              |
| GET     | `/api/me`               | Aktueller Benutzer                    |
| GET     | `/api/calendar`         | Kalender für einen Monat              |
| POST    | `/api/signup`           | Für Fahrdienst anmelden               |
| DELETE  | `/api/signup`           | Vom Fahrdienst abmelden               |
| PUT     | `/api/signup/children`  | Kinder einer Anmeldung aktualisieren  |
| GET     | `/api/children`         | Eigene Kinder abrufen                 |
| POST    | `/api/children`         | Kind hinzufügen                       |
| DELETE  | `/api/children`         | Kind entfernen                        |
| GET     | `/api/children/all`     | Alle Kinder abrufen                   |
| GET     | `/api/insights`         | Fahrdienst-Statistik                  |
| GET     | `/api/alerts`           | Warnmeldungen für fehlende Kapazität  |

## Kapazitätslogik

```
PKW  = 4 Kinderplätze
Bus  = 8 Kinderplätze

Für jeden Montag:
  Gesamtkapazität = Σ(PKW-Fahrer × 4 + Bus-Fahrer × 8)
  Angemeldete Kinder = Anzahl eindeutiger Kinder
  Verbleibend = Gesamtkapazität − Angemeldete Kinder

  Verbleibend >= 0: "✅ X/Y Plätze belegt"
  Verbleibend < 0:  "⚠️ Noch Z Plätze benötigt!"
```

## Lizenz

MIT
