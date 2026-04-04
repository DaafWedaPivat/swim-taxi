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

- **Backend:** Go (net/http, MySQL)
- **Frontend:** HTML, CSS, Vanilla JavaScript
- **Datenbank:** MySQL/MariaDB (z.B. 8.0/10.11)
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
- MySQL 8+/MariaDB 10.11+

### Datenbank einrichten

```bash
# MySQL/MariaDB starten (mit Docker)
docker run -d \
  --name swimtaxi-db \
  -e MYSQL_ROOT_PASSWORD=swimtaxi \
  -e MYSQL_DATABASE=swimtaxi \
  -e MYSQL_USER=swimtaxi \
  -e MYSQL_PASSWORD=swimtaxi \
  -p 3306:3306 \
  mysql:8.0
```

### Server starten

```bash
# Abhängigkeiten installieren
go mod download

# Server starten
DB_HOST=localhost DB_PORT=3306 DB_USER=swimtaxi DB_PASSWORD=swimtaxi DB_NAME=swimtaxi go run .

# Live-Reload (optional, mit Air)
# 1) Air installieren: go install github.com/air-verse/air@latest
# 2) Live-Reload starten:
air
```

App ist unter `http://localhost:8080` erreichbar.

## Umgebungsvariablen

| Variable          | Standard              | Beschreibung                                 |
|-------------------|-----------------------|----------------------------------------------|
| `DB_HOST`         | `localhost`           | Datenbankserver                              |
| `DB_PORT`         | `3306`                | Datenbankport                                |
| `DB_USER`         | `swimtaxi`            | Datenbankbenutzer                            |
| `DB_PASSWORD`     | `swimtaxi`            | Datenbankpasswort                            |
| `DB_NAME`         | `swimtaxi`            | Datenbankname                                |
| `DATABASE_URL`    | —                     | Vollständige MySQL-DSN (optional)            |
| `SMTP_HOST`       | —                     | SMTP Hostname                                |
| `SMTP_PORT`       | —                     | SMTP Port                                    |
| `SMTP_USER`       | —                     | SMTP Benutzername                            |
| `SMTP_PASSWORD`   | —                     | SMTP Passwort                                |
| `SMTP_FROM`       | —                     | Absenderadresse (fällt sonst auf SMTP_USER)  |
| `PORT`            | `8080`                | Server-Port                                  |
| `COOKIE_SECURE`   | `false`               | `true` für HTTPS-Produktion                  |

## Datenbankschema

```sql
-- Benutzer (Eltern)
users: id, username, displayname, email, password_hash, created_at

-- Fahrdaten (Montage)
driving_dates: id, drive_date, created_at

-- Anmeldungen
signups: id, user_id, driving_date_id, car_type, created_at

-- Kinder
children: id, name, parent_user_id, created_at

-- Kinder pro Anmeldung
signup_children: id, signup_id, child_id, created_at

-- Nachrichten
messages: id, user_id, message, created_at
```

## API-Endpunkte

| Methode | Pfad                    | Beschreibung                                      |
|---------|-------------------------|---------------------------------------------------|
| POST    | `/api/register`         | Benutzer registrieren (inkl. E-Mail)              |
| POST    | `/api/login`            | Anmelden                                          |
| POST    | `/api/logout`           | Abmelden                                          |
| GET     | `/api/me`               | Aktueller Benutzer                                |
| PUT     | `/api/me`               | E-Mail-Adresse speichern/aktualisieren            |
| GET     | `/api/calendar`         | Kalender für einen Monat                          |
| POST    | `/api/signup`           | Für Fahrdienst anmelden                           |
| DELETE  | `/api/signup`           | Vom Fahrdienst abmelden                           |
| PUT     | `/api/signup/children`  | Kinder einer Anmeldung aktualisieren              |
| GET     | `/api/children`         | Eigene Kinder abrufen                             |
| POST    | `/api/children`         | Kind hinzufügen                                   |
| DELETE  | `/api/children`         | Kind entfernen                                    |
| GET     | `/api/children/all`     | Alle Kinder abrufen                               |
| GET     | `/api/insights`         | Fahrdienst-Statistik                              |
| GET     | `/api/insights/history` | Historische Fahrdienst-Statistik                  |
| GET     | `/api/chat`             | Letzte Chat-Nachrichten                           |
| POST    | `/api/chat`             | Chat-Nachricht senden (`send_email` optional)     |
| GET     | `/api/alerts`           | Warnmeldungen für fehlende Kapazität              |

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
## How to debug
´´´bash
DB_DATA_DIR=~/Documents/projects/swim-taxi/data/swim-taxi-database docker-compose up -d db
docker compose stop db
´´´
## Nächste Schritte
 - [] Kalenderüberblick als kleine Anzeige für nächste 4 Wochen
 - [] Wettkampf als neuen Termin
 - [x] Statistik/Ranking besser als Tortendiagramm
 - [] Farbzuweisung für Nutzer -> bessere Chatübersicht
 - [] Verbesserung der Kalendernavigation (<> Monat Jahr -- Jahr-Monat -> manuel)
 - [x] Go Air Paket für komfortablere Entwicklung
 - [x] Emailaddresse als mögliche Rezipienten für Chatnachrichten
 - [] Für Termin zunächst alle Kinder ausgewählt (primär eigene Kinder abmeldbar), wofür dann Fahrer gesucht werden
 - [] Tags für bessere Zuordbarkeit der Fahrten (z. B.: Erfurt usw.)
 - [] Manuelle Deaktivierung von Terminen (bspw. aufgrund von Ferien)
 - [] Admin als Rolle -> Registrierungs- und Kinderverwaltungsrechte

## Lizenz

MIT
