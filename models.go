package main

import (
"database/sql"
"errors"
"fmt"
"log"
"os"
"time"

_ "github.com/lib/pq"
"golang.org/x/crypto/bcrypt"
)

// Fahrzeugkapazitäten
const (
CapPKW = 4
CapBus = 8
)


// Sentinel-Fehler für bekannte Fehlerbedingungen
var (
	ErrKindNichtGefunden     = errors.New("kind nicht gefunden")
	ErrAnmeldungNichtGefunden = errors.New("anmeldung nicht gefunden")
)

// User repräsentiert ein registriertes Elternteil
type User struct {
ID          int       `json:"id"`
Username    string    `json:"username"`
DisplayName string    `json:"displayname"`
CreatedAt   time.Time `json:"created_at"`
}

// DrivingDate repräsentiert einen Montag-Fahrdienst-Slot
type DrivingDate struct {
ID        int       `json:"id"`
DriveDate time.Time `json:"drive_date"`
CreatedAt time.Time `json:"created_at"`
}

// Signup repräsentiert eine Anmeldung eines Elternteils für ein Datum
type Signup struct {
ID            int       `json:"id"`
UserID        int       `json:"user_id"`
DrivingDateID int       `json:"driving_date_id"`
CarType       string    `json:"car_type"`
CreatedAt     time.Time `json:"created_at"`
}

// Child repräsentiert ein Kind eines Elternteils
type Child struct {
ID           int       `json:"id"`
Name         string    `json:"name"`
ParentUserID int       `json:"parent_user_id"`
CreatedAt    time.Time `json:"created_at"`
}

// ChildWithParent enthält Kind-Info mit Eltern-Anzeigename
type ChildWithParent struct {
ID                int    `json:"id"`
Name              string `json:"name"`
ParentUserID      int    `json:"parent_user_id"`
ParentDisplayName string `json:"parent_displayname"`
}

// Driver enthält Info über einen angemeldeten Fahrer
type Driver struct {
UserID      int              `json:"user_id"`
DisplayName string           `json:"displayname"`
CarType     string           `json:"car_type"`
Children    []ChildWithParent `json:"children"`
}

// CalendarDay enthält ein Fahrdatum mit Fahrer-Info und Kapazität
type CalendarDay struct {
Date          string   `json:"date"`
DateID        int      `json:"date_id"`
Drivers       []Driver `json:"drivers"`
DriverCount   int      `json:"driver_count"`
SignedUp      bool     `json:"signed_up"`
TotalCapacity int      `json:"total_capacity"`
TotalChildren int      `json:"total_children"`
Remaining     int      `json:"remaining"`
}

// InsightRow enthält Fahrt-Statistiken pro Benutzer
type InsightRow struct {
UserID      int    `json:"user_id"`
DisplayName string `json:"displayname"`
DriveCount  int    `json:"drive_count"`
}

var db *sql.DB

func initDB() {
dsn := os.Getenv("DATABASE_URL")
if dsn == "" {
host := getenv("DB_HOST", "localhost")
port := getenv("DB_PORT", "5432")
user := getenv("DB_USER", "swimtaxi")
password := getenv("DB_PASSWORD", "swimtaxi")
dbname := getenv("DB_NAME", "swimtaxi")
dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
host, port, user, password, dbname)
}

var err error
db, err = sql.Open("postgres", dsn)
if err != nil {
log.Fatalf("Datenbankverbindung konnte nicht geöffnet werden: %v", err)
}

// Wiederholungsverbindung für Docker-Start
for i := 0; i < 15; i++ {
err = db.Ping()
if err == nil {
break
}
log.Printf("Warte auf Datenbank... (%d/15): %v", i+1, err)
time.Sleep(2 * time.Second)
}
if err != nil {
log.Fatalf("Datenbankverbindung fehlgeschlagen: %v", err)
}

db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)

if err := runSchema(); err != nil {
log.Fatalf("Schema-Anwendung fehlgeschlagen: %v", err)
}
log.Println("Datenbank verbunden und Schema angewendet.")
}

func runSchema() error {
schema := `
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

ALTER TABLE signups ADD COLUMN IF NOT EXISTS car_type VARCHAR(10) NOT NULL DEFAULT 'pkw';
`
_, err := db.Exec(schema)
return err
}

func getenv(key, fallback string) string {
if v := os.Getenv(key); v != "" {
return v
}
return fallback
}

// createUser legt einen neuen Benutzer mit gehashtem Passwort an
func createUser(username, displayname, password string) (*User, error) {
hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
if err != nil {
return nil, err
}
var u User
err = db.QueryRow(
`INSERT INTO users (username, displayname, password_hash) VALUES ($1, $2, $3) RETURNING id, username, displayname, created_at`,
username, displayname, string(hash),
).Scan(&u.ID, &u.Username, &u.DisplayName, &u.CreatedAt)
if err != nil {
return nil, err
}
return &u, nil
}

// getUserByUsernameWithHash gibt einen Benutzer inklusive Passwort-Hash zurück
func getUserByUsernameWithHash(username string) (int, string, string, string, error) {
var id int
var uname, displayname, hash string
err := db.QueryRow(
`SELECT id, username, displayname, password_hash FROM users WHERE username = $1`,
username,
).Scan(&id, &uname, &displayname, &hash)
return id, uname, displayname, hash, err
}

// getUserByID gibt einen Benutzer anhand der ID zurück
func getUserByID(id int) (*User, error) {
var u User
err := db.QueryRow(
`SELECT id, username, displayname, created_at FROM users WHERE id = $1`, id,
).Scan(&u.ID, &u.Username, &u.DisplayName, &u.CreatedAt)
if err != nil {
return nil, err
}
return &u, nil
}

// getChildrenForUser gibt alle Kinder eines Elternteils zurück
func getChildrenForUser(userID int) ([]Child, error) {
rows, err := db.Query(
`SELECT id, name, parent_user_id, created_at FROM children WHERE parent_user_id = $1 ORDER BY name`,
userID,
)
if err != nil {
return nil, err
}
defer rows.Close()

var children []Child
for rows.Next() {
var c Child
if err := rows.Scan(&c.ID, &c.Name, &c.ParentUserID, &c.CreatedAt); err != nil {
return nil, err
}
children = append(children, c)
}
return children, rows.Err()
}

// getAllChildren gibt alle Kinder aller Eltern zurück (mit Eltern-Anzeigename)
func getAllChildren() ([]ChildWithParent, error) {
rows, err := db.Query(`
SELECT c.id, c.name, c.parent_user_id, u.displayname
FROM children c
JOIN users u ON u.id = c.parent_user_id
ORDER BY u.displayname, c.name
`)
if err != nil {
return nil, err
}
defer rows.Close()

var children []ChildWithParent
for rows.Next() {
var c ChildWithParent
if err := rows.Scan(&c.ID, &c.Name, &c.ParentUserID, &c.ParentDisplayName); err != nil {
return nil, err
}
children = append(children, c)
}
return children, rows.Err()
}

// addChild fügt ein Kind für einen Benutzer hinzu
func addChild(userID int, name string) (*Child, error) {
var c Child
err := db.QueryRow(
`INSERT INTO children (name, parent_user_id) VALUES ($1, $2) RETURNING id, name, parent_user_id, created_at`,
name, userID,
).Scan(&c.ID, &c.Name, &c.ParentUserID, &c.CreatedAt)
if err != nil {
return nil, err
}
return &c, nil
}

// removeChild entfernt ein Kind (nur wenn es dem Benutzer gehört)
func removeChild(userID, childID int) error {
res, err := db.Exec(
`DELETE FROM children WHERE id = $1 AND parent_user_id = $2`,
childID, userID,
)
if err != nil {
return err
}
n, _ := res.RowsAffected()
if n == 0 {
return ErrKindNichtGefunden
}
return nil
}

// carTypeCapacity gibt die Kapazität für einen Fahrzeugtyp zurück
func carTypeCapacity(carType string) int {
if carType == "bus" {
return CapBus
}
return CapPKW
}

// ensureMondaysForMonth erstellt driving_date-Einträge für alle Montage des Monats
func ensureMondaysForMonth(year, month int) error {
firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
offset := int(time.Monday - firstDay.Weekday())
if offset < 0 {
offset += 7
}
firstMonday := firstDay.AddDate(0, 0, offset)

for d := firstMonday; d.Month() == time.Month(month); d = d.AddDate(0, 0, 7) {
_, err := db.Exec(
`INSERT INTO driving_dates (drive_date) VALUES ($1) ON CONFLICT (drive_date) DO NOTHING`,
d.Format("2006-01-02"),
)
if err != nil {
return err
}
}
return nil
}

// getCalendarForMonth gibt alle Montage eines Monats mit Fahrer-Info zurück
func getCalendarForMonth(year, month, currentUserID int) ([]CalendarDay, error) {
if err := ensureMondaysForMonth(year, month); err != nil {
return nil, err
}

firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
lastDay := firstDay.AddDate(0, 1, -1)

rows, err := db.Query(`
SELECT dd.id, dd.drive_date,
       u.id, u.displayname, s.car_type, s.id
FROM driving_dates dd
LEFT JOIN signups s ON s.driving_date_id = dd.id
LEFT JOIN users u ON u.id = s.user_id
WHERE dd.drive_date >= $1 AND dd.drive_date <= $2
ORDER BY dd.drive_date, u.displayname
`, firstDay.Format("2006-01-02"), lastDay.Format("2006-01-02"))
if err != nil {
return nil, err
}
defer rows.Close()

dayMap := make(map[string]*CalendarDay)
var dayOrder []string

type signupKey struct {
dateStr  string
signupID int
}
signupDriverIdx := make(map[signupKey]int)
signupDateMap := make(map[int]string)

for rows.Next() {
var dateID int
var driveDate time.Time
var userID sql.NullInt64
var displayName sql.NullString
var carType sql.NullString
var signupID sql.NullInt64

if err := rows.Scan(&dateID, &driveDate, &userID, &displayName, &carType, &signupID); err != nil {
return nil, err
}
dateStr := driveDate.Format("2006-01-02")
if _, ok := dayMap[dateStr]; !ok {
dayMap[dateStr] = &CalendarDay{
Date:    dateStr,
DateID:  dateID,
Drivers: []Driver{},
}
dayOrder = append(dayOrder, dateStr)
}
if userID.Valid && signupID.Valid {
ct := "pkw"
if carType.Valid {
ct = carType.String
}
driver := Driver{
UserID:      int(userID.Int64),
DisplayName: displayName.String,
CarType:     ct,
Children:    []ChildWithParent{},
}
idx := len(dayMap[dateStr].Drivers)
dayMap[dateStr].Drivers = append(dayMap[dateStr].Drivers, driver)
sid := int(signupID.Int64)
signupDriverIdx[signupKey{dateStr, sid}] = idx
signupDateMap[sid] = dateStr
}
}
if err := rows.Err(); err != nil {
return nil, err
}

// Kinder-Abfrage für alle Anmeldungen im Monat
childRows, err := db.Query(`
SELECT sc.signup_id, c.id, c.name, c.parent_user_id, u.displayname
FROM signup_children sc
JOIN children c ON c.id = sc.child_id
JOIN users u ON u.id = c.parent_user_id
JOIN signups s ON s.id = sc.signup_id
JOIN driving_dates dd ON dd.id = s.driving_date_id
WHERE dd.drive_date >= $1 AND dd.drive_date <= $2
ORDER BY sc.signup_id, c.name
`, firstDay.Format("2006-01-02"), lastDay.Format("2006-01-02"))
if err != nil {
return nil, err
}
defer childRows.Close()

for childRows.Next() {
var sID int
var child ChildWithParent
if err := childRows.Scan(&sID, &child.ID, &child.Name, &child.ParentUserID, &child.ParentDisplayName); err != nil {
return nil, err
}
dateStr, ok := signupDateMap[sID]
if !ok {
continue
}
idx, ok := signupDriverIdx[signupKey{dateStr, sID}]
if !ok {
continue
}
dayMap[dateStr].Drivers[idx].Children = append(dayMap[dateStr].Drivers[idx].Children, child)
}
if err := childRows.Err(); err != nil {
return nil, err
}

result := make([]CalendarDay, 0, len(dayOrder))
for _, dateStr := range dayOrder {
day := dayMap[dateStr]
day.DriverCount = len(day.Drivers)

totalCap := 0
childSet := make(map[int]struct{})
for _, d := range day.Drivers {
totalCap += carTypeCapacity(d.CarType)
if d.UserID == currentUserID {
day.SignedUp = true
}
for _, ch := range d.Children {
childSet[ch.ID] = struct{}{}
}
}
day.TotalCapacity = totalCap
day.TotalChildren = len(childSet)
day.Remaining = totalCap - day.TotalChildren

result = append(result, *day)
}
return result, nil
}

// signupForDate meldet einen Benutzer für ein Datum an (mit Fahrzeugtyp und Kinder)
func signupForDate(userID, drivingDateID int, carType string, childIDs []int) error {
if carType != "pkw" && carType != "bus" {
carType = "pkw"
}

var signupID int
err := db.QueryRow(
`INSERT INTO signups (user_id, driving_date_id, car_type) VALUES ($1, $2, $3) RETURNING id`,
userID, drivingDateID, carType,
).Scan(&signupID)
if err != nil {
return err
}

for _, childID := range childIDs {
_, err := db.Exec(
`INSERT INTO signup_children (signup_id, child_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
signupID, childID,
)
if err != nil {
log.Printf("Kind %d konnte nicht zur Anmeldung %d hinzugefügt werden: %v", childID, signupID, err)
}
}
return nil
}

// getSignupID gibt die Anmeldungs-ID für einen Benutzer und ein Datum zurück
func getSignupID(userID, drivingDateID int) (int, error) {
var id int
err := db.QueryRow(
`SELECT id FROM signups WHERE user_id = $1 AND driving_date_id = $2`,
userID, drivingDateID,
).Scan(&id)
return id, err
}

// updateSignupChildren aktualisiert die Kinder einer Anmeldung
func updateSignupChildren(signupID int, childIDs []int) error {
tx, err := db.Begin()
if err != nil {
return err
}
defer tx.Rollback()

_, err = tx.Exec(`DELETE FROM signup_children WHERE signup_id = $1`, signupID)
if err != nil {
return err
}

for _, childID := range childIDs {
_, err := tx.Exec(
`INSERT INTO signup_children (signup_id, child_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
signupID, childID,
)
if err != nil {
return err
}
}
return tx.Commit()
}

// removeSignup entfernt eine Anmeldung eines Benutzers für ein Datum
func removeSignup(userID, drivingDateID int) error {
res, err := db.Exec(
`DELETE FROM signups WHERE user_id = $1 AND driving_date_id = $2`,
userID, drivingDateID,
)
if err != nil {
return err
}
n, _ := res.RowsAffected()
if n == 0 {
return ErrAnmeldungNichtGefunden
}
return nil
}

// getInsights gibt Fahrt-Statistiken pro Benutzer zurück
func getInsights() ([]InsightRow, error) {
rows, err := db.Query(`
SELECT u.id, u.displayname, COUNT(s.id) as drive_count
FROM users u
LEFT JOIN signups s ON s.user_id = u.id
GROUP BY u.id, u.displayname
ORDER BY drive_count DESC, u.displayname ASC
`)
if err != nil {
return nil, err
}
defer rows.Close()

var insights []InsightRow
for rows.Next() {
var r InsightRow
if err := rows.Scan(&r.UserID, &r.DisplayName, &r.DriveCount); err != nil {
return nil, err
}
insights = append(insights, r)
}
return insights, rows.Err()
}

// getAlerts gibt bevorstehende Montage zurück, für die noch Kapazität fehlt
func getAlerts() ([]CalendarDay, error) {
now := time.Now().UTC()
until := now.AddDate(0, 0, 56)

_ = ensureMondaysForMonth(now.Year(), int(now.Month()))
next := now.AddDate(0, 1, 0)
_ = ensureMondaysForMonth(next.Year(), int(next.Month()))
nextnext := now.AddDate(0, 2, 0)
_ = ensureMondaysForMonth(nextnext.Year(), int(nextnext.Month()))

rows, err := db.Query(`
SELECT dd.id, dd.drive_date,
       COALESCE(SUM(CASE WHEN s.car_type = 'bus' THEN 8 ELSE 4 END), 0) as total_capacity,
       COUNT(DISTINCT sc.child_id) as total_children,
       COUNT(DISTINCT s.id) as driver_count
FROM driving_dates dd
LEFT JOIN signups s ON s.driving_date_id = dd.id
LEFT JOIN signup_children sc ON sc.signup_id = s.id
WHERE dd.drive_date >= $1 AND dd.drive_date <= $2
GROUP BY dd.id, dd.drive_date
HAVING COUNT(DISTINCT sc.child_id) > COALESCE(SUM(CASE WHEN s.car_type = 'bus' THEN 8 ELSE 4 END), 0)
   OR (COUNT(DISTINCT s.id) = 0)
ORDER BY dd.drive_date
`, now.Format("2006-01-02"), until.Format("2006-01-02"))
if err != nil {
return nil, err
}
defer rows.Close()

var alerts []CalendarDay
for rows.Next() {
var day CalendarDay
var driveDate time.Time
if err := rows.Scan(&day.DateID, &driveDate, &day.TotalCapacity, &day.TotalChildren, &day.DriverCount); err != nil {
return nil, err
}
day.Date = driveDate.Format("2006-01-02")
day.Remaining = day.TotalCapacity - day.TotalChildren
day.Drivers = []Driver{}
alerts = append(alerts, day)
}
return alerts, rows.Err()
}
