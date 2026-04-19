package main

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

// Fahrzeugkapazitäten
const (
	CapPKW = 4
	CapBus = 8
)

// Sentinel-Fehler für bekannte Fehlerbedingungen
var (
	ErrKindNichtGefunden      = errors.New("kind nicht gefunden")
	ErrAnmeldungNichtGefunden = errors.New("anmeldung nicht gefunden")
	ErrColorUnavailable       = errors.New("farbe bereits vergeben")
	ErrColorInvalid           = errors.New("ungültige farbe")
)

var userColorPalette = []string{
	"#1d4ed8", "#b91c1c", "#047857", "#b45309",
	"#0f766e", "#4338ca", "#be185d", "#166534",
	"#0369a1", "#7c2d12", "#4c1d95", "#a16207",
	"#0e7490", "#9f1239", "#14532d", "#92400e",
}

const colorDistanceThresholdSq = 6200

// User repräsentiert ein registriertes Elternteil
type User struct {
	ID          int       `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayname"`
	Color       string    `json:"color"`
	Email       string    `json:"email,omitempty"`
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
	UserID      int               `json:"user_id"`
	DisplayName string            `json:"displayname"`
	CarType     string            `json:"car_type"`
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
	Color       string `json:"color"`
	DriveCount  int    `json:"drive_count"`
}

type ColorOption struct {
	Hex       string `json:"hex"`
	Available bool   `json:"available"`
}

// SchoolYear repräsentiert ein Schuljahr (1. August – 31. Juli)
type SchoolYear struct {
	Name      string    `json:"name"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// SchoolYearInsights enthält Statistiken für ein Schuljahr
type SchoolYearInsights struct {
	SchoolYear string       `json:"school_year"`
	StartDate  string       `json:"start_date"`
	EndDate    string       `json:"end_date"`
	Insights   []InsightRow `json:"insights"`
}

// ChatMessage repräsentiert eine Chat-Nachricht
type ChatMessage struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	DisplayName string    `json:"displayname"`
	Color       string    `json:"color"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

var db *sql.DB

func initDB() {
	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "3306")
	user := getenv("DB_USER", "swimtaxi")
	password := getenv("DB_PASSWORD", "swimtaxi")
	dbname := getenv("DB_NAME", "swimtaxi")

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4",
			user, password, host, port, dbname)
	}

	var err error
	db, err = sql.Open("mysql", dsn)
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
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(50) UNIQUE NOT NULL,
			displayname VARCHAR(100) NOT NULL,
			color VARCHAR(7) NULL,
			email VARCHAR(255) NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS driving_dates (
			id INT AUTO_INCREMENT PRIMARY KEY,
			drive_date DATE UNIQUE NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS signups (
			id INT AUTO_INCREMENT PRIMARY KEY,
			user_id INT NOT NULL,
			driving_date_id INT NOT NULL,
			car_type VARCHAR(10) NOT NULL DEFAULT 'pkw',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE KEY unique_user_date (user_id, driving_date_id),
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
			FOREIGN KEY (driving_date_id) REFERENCES driving_dates(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS children (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			parent_user_id INT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (parent_user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS signup_children (
			id INT AUTO_INCREMENT PRIMARY KEY,
			signup_id INT NOT NULL,
			child_id INT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE KEY unique_signup_child (signup_id, child_id),
			FOREIGN KEY (signup_id) REFERENCES signups(id) ON DELETE CASCADE,
			FOREIGN KEY (child_id) REFERENCES children(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS school_years (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(20) NOT NULL,
			start_date DATE NOT NULL,
			end_date DATE NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id INT AUTO_INCREMENT PRIMARY KEY,
			user_id INT NOT NULL,
			message TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email VARCHAR(255) NULL`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS color VARCHAR(7) NULL`,
		`CREATE INDEX IF NOT EXISTS idx_signups_user_id ON signups(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_signups_driving_date_id ON signups(driving_date_id)`,
		`CREATE INDEX IF NOT EXISTS idx_driving_dates_drive_date ON driving_dates(drive_date)`,
		`CREATE INDEX IF NOT EXISTS idx_children_parent_user_id ON children(parent_user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_signup_children_signup_id ON signup_children(signup_id)`,
		`CREATE INDEX IF NOT EXISTS idx_signup_children_child_id ON signup_children(child_id)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_color ON users(color)`,
	}

	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("schema-Anweisung fehlgeschlagen: %v\nSQL: %s", err, stmt)
		}
	}

	if err := backfillMissingUserColors(); err != nil {
		return fmt.Errorf("user-farben konnten nicht ergänzt werden: %w", err)
	}
	return nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// createUser legt einen neuen Benutzer mit gehashtem Passwort an
func createUser(username, displayname, email, password, preferredColor string) (*User, error) {
	email = strings.TrimSpace(email)
	color, err := assignUserColor(preferredColor)
	if err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	result, err := db.Exec(
		`INSERT INTO users (username, displayname, color, email, password_hash) VALUES (?, ?, ?, NULLIF(?, ''), ?)`,
		username, displayname, color, email, string(hash),
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return getUserByID(int(id))
}

// getUserByUsernameWithHash gibt einen Benutzer inklusive Passwort-Hash zurück
func getUserByUsernameWithHash(username string) (int, string, string, string, error) {
	var id int
	var uname, displayname, hash string
	err := db.QueryRow(
		`SELECT id, username, displayname, password_hash FROM users WHERE username = ?`,
		username,
	).Scan(&id, &uname, &displayname, &hash)
	return id, uname, displayname, hash, err
}

// getUserByID gibt einen Benutzer anhand der ID zurück
func getUserByID(id int) (*User, error) {
	var u User
	err := db.QueryRow(
		`SELECT id, username, displayname, COALESCE(color, ''), COALESCE(email, ''), created_at FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Username, &u.DisplayName, &u.Color, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func normalizeColor(color string) (string, bool) {
	color = strings.TrimSpace(strings.ToLower(color))
	if color == "" {
		return "", false
	}
	if len(color) != 7 || color[0] != '#' {
		return "", false
	}
	if _, err := strconv.ParseUint(color[1:], 16, 32); err != nil {
		return "", false
	}
	return color, true
}

func isPaletteColor(color string) bool {
	for _, p := range userColorPalette {
		if color == p {
			return true
		}
	}
	return false
}

func getUsedUserColors() (map[string]struct{}, error) {
	rows, err := db.Query(`SELECT color FROM users WHERE color IS NOT NULL AND color != ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	used := make(map[string]struct{})
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		if normalized, ok := normalizeColor(c); ok {
			used[normalized] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return used, nil
}

func pickRandomColor(colors []string) (string, error) {
	if len(colors) == 0 {
		return "", fmt.Errorf("keine farben verfügbar")
	}
	max := big.NewInt(int64(len(colors)))
	i, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return colors[int(i.Int64())], nil
}

func parseColor(color string) (int, int, int, bool) {
	if _, ok := normalizeColor(color); !ok {
		return 0, 0, 0, false
	}
	r, errR := strconv.ParseInt(color[1:3], 16, 64)
	g, errG := strconv.ParseInt(color[3:5], 16, 64)
	b, errB := strconv.ParseInt(color[5:7], 16, 64)
	if errR != nil || errG != nil || errB != nil {
		return 0, 0, 0, false
	}
	return int(r), int(g), int(b), true
}

func colorDistanceSq(a, b string) int {
	ar, ag, ab, okA := parseColor(a)
	br, bg, bb, okB := parseColor(b)
	if !okA || !okB {
		return 0
	}
	dr := ar - br
	dg := ag - bg
	db := ab - bb
	return dr*dr + dg*dg + db*db
}

func generateDistinctColor(used map[string]struct{}) (string, error) {
	for attempt := 0; attempt < 800; attempt++ {
		n, err := rand.Int(rand.Reader, big.NewInt(1<<24))
		if err != nil {
			return "", err
		}
		candidate := fmt.Sprintf("#%06x", n.Int64())
		if _, exists := used[candidate]; exists {
			continue
		}
		minDist := math.MaxInt
		for c := range used {
			d := colorDistanceSq(candidate, c)
			if d < minDist {
				minDist = d
			}
		}
		if len(used) == 0 || minDist >= colorDistanceThresholdSq {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("konnte keine ausreichend unterschiedliche farbe erzeugen")
}

func pickAutomaticUserColor(used map[string]struct{}) (string, error) {
	availablePalette := make([]string, 0, len(userColorPalette))
	for _, p := range userColorPalette {
		if _, exists := used[p]; !exists {
			availablePalette = append(availablePalette, p)
		}
	}
	if len(availablePalette) > 0 {
		return pickRandomColor(availablePalette)
	}
	return generateDistinctColor(used)
}

func assignUserColor(preferredColor string) (string, error) {
	used, err := getUsedUserColors()
	if err != nil {
		return "", err
	}

	if preferredColor != "" {
		normalized, ok := normalizeColor(preferredColor)
		if !ok || !isPaletteColor(normalized) {
			return "", ErrColorInvalid
		}
		if _, exists := used[normalized]; exists {
			return "", ErrColorUnavailable
		}
		return normalized, nil
	}

	return pickAutomaticUserColor(used)
}

func backfillMissingUserColors() error {
	rows, err := db.Query(`SELECT id, COALESCE(color, '') AS color FROM users ORDER BY created_at, id`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type userRow struct {
		id    int
		color string
	}
	all := []userRow{}
	used := make(map[string]struct{})
	for rows.Next() {
		var u userRow
		if err := rows.Scan(&u.id, &u.color); err != nil {
			return err
		}
		if c, ok := normalizeColor(u.color); ok {
			used[c] = struct{}{}
			u.color = c
		} else {
			u.color = ""
		}
		all = append(all, u)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, u := range all {
		if u.color != "" {
			continue
		}
		color, err := pickAutomaticUserColor(used)
		if err != nil {
			return err
		}
		if _, err := db.Exec(`UPDATE users SET color = ? WHERE id = ?`, color, u.id); err != nil {
			return err
		}
		used[color] = struct{}{}
	}

	return nil
}

func getRegistrationColorPalette() ([]ColorOption, error) {
	used, err := getUsedUserColors()
	if err != nil {
		return nil, err
	}
	result := make([]ColorOption, 0, len(userColorPalette))
	for _, c := range userColorPalette {
		_, exists := used[c]
		result = append(result, ColorOption{
			Hex:       c,
			Available: !exists,
		})
	}
	return result, nil
}

func updateUserEmail(userID int, email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		_, err := db.Exec(`UPDATE users SET email = NULL WHERE id = ?`, userID)
		return err
	}
	_, err := db.Exec(`UPDATE users SET email = ? WHERE id = ?`, email, userID)
	return err
}

func getAllUserEmailsExcept(excludeUserID int) ([]string, error) {
	rows, err := db.Query(
		`SELECT email FROM users WHERE email IS NOT NULL AND email != '' AND id != ?`,
		excludeUserID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var emails []string
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		emails = append(emails, email)
	}
	return emails, rows.Err()
}

// getChildrenForUser gibt alle Kinder eines Elternteils zurück
func getChildrenForUser(userID int) ([]Child, error) {
	rows, err := db.Query(
		`SELECT id, name, parent_user_id, created_at FROM children WHERE parent_user_id = ? ORDER BY name`,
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
	result, err := db.Exec(
		`INSERT INTO children (name, parent_user_id) VALUES (?, ?)`,
		name, userID,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	var c Child
	err = db.QueryRow(
		`SELECT id, name, parent_user_id, created_at FROM children WHERE id = ?`, id,
	).Scan(&c.ID, &c.Name, &c.ParentUserID, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// removeChild entfernt ein Kind (nur wenn es dem Benutzer gehört)
func removeChild(userID, childID int) error {
	res, err := db.Exec(
		`DELETE FROM children WHERE id = ? AND parent_user_id = ?`,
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
			`INSERT IGNORE INTO driving_dates (drive_date) VALUES (?)`,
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
		WHERE dd.drive_date >= ? AND dd.drive_date <= ?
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
		WHERE dd.drive_date >= ? AND dd.drive_date <= ?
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

	result, err := db.Exec(
		`INSERT INTO signups (user_id, driving_date_id, car_type) VALUES (?, ?, ?)`,
		userID, drivingDateID, carType,
	)
	if err != nil {
		return err
	}
	signupID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, childID := range childIDs {
		_, err := db.Exec(
			`INSERT IGNORE INTO signup_children (signup_id, child_id) VALUES (?, ?)`,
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
		`SELECT id FROM signups WHERE user_id = ? AND driving_date_id = ?`,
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

	_, err = tx.Exec(`DELETE FROM signup_children WHERE signup_id = ?`, signupID)
	if err != nil {
		return err
	}

	for _, childID := range childIDs {
		_, err := tx.Exec(
			`INSERT IGNORE INTO signup_children (signup_id, child_id) VALUES (?, ?)`,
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
		`DELETE FROM signups WHERE user_id = ? AND driving_date_id = ?`,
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

// getCurrentSchoolYear gibt das aktuelle Schuljahr zurück
// Ein Schuljahr läuft vom 1. August bis 31. Juli des Folgejahres
func getCurrentSchoolYear() SchoolYear {
	now := time.Now()
	var startYear int
	if now.Month() >= time.August {
		startYear = now.Year()
	} else {
		startYear = now.Year() - 1
	}
	return SchoolYear{
		Name:      fmt.Sprintf("%d/%d", startYear, startYear+1),
		StartDate: time.Date(startYear, time.August, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(startYear+1, time.July, 31, 0, 0, 0, 0, time.UTC),
	}
}

// getSchoolYearByName gibt ein Schuljahr für einen Namen wie "2025/2026" zurück
func getSchoolYearByName(name string) (SchoolYear, bool) {
	var startYear, endYear int
	if _, err := fmt.Sscanf(name, "%d/%d", &startYear, &endYear); err != nil {
		return SchoolYear{}, false
	}
	if endYear != startYear+1 {
		return SchoolYear{}, false
	}
	return SchoolYear{
		Name:      name,
		StartDate: time.Date(startYear, time.August, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(endYear, time.July, 31, 0, 0, 0, 0, time.UTC),
	}, true
}

// getInsightsForPeriod gibt Fahrt-Statistiken für einen Zeitraum zurück
func getInsightsForPeriod(startDate, endDate time.Time) ([]InsightRow, error) {
	rows, err := db.Query(`
		SELECT u.id, u.displayname, COALESCE(u.color, ''), COUNT(s.id) AS drive_count
		FROM users u
		LEFT JOIN signups s ON s.user_id = u.id
			AND s.driving_date_id IN (
				SELECT id FROM driving_dates WHERE drive_date >= ? AND drive_date <= ?
			)
		GROUP BY u.id, u.displayname, u.color
		ORDER BY drive_count DESC, u.displayname ASC
	`, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var insights []InsightRow
	for rows.Next() {
		var r InsightRow
		if err := rows.Scan(&r.UserID, &r.DisplayName, &r.Color, &r.DriveCount); err != nil {
			return nil, err
		}
		insights = append(insights, r)
	}
	return insights, rows.Err()
}

// getInsights gibt Fahrt-Statistiken für das aktuelle Schuljahr zurück
func getInsights() ([]InsightRow, error) {
	sy := getCurrentSchoolYear()
	return getInsightsForPeriod(sy.StartDate, sy.EndDate)
}

// getHistoricalInsights gibt Statistiken für alle vergangenen Schuljahre zurück
func getHistoricalInsights() ([]SchoolYearInsights, error) {
	current := getCurrentSchoolYear()

	// Frühestes Fahrdatum mit Anmeldung vor dem aktuellen Schuljahr ermitteln
	var earliestStr sql.NullString
	err := db.QueryRow(`
		SELECT MIN(DATE_FORMAT(dd.drive_date, '%Y-%m-%d'))
		FROM driving_dates dd
		INNER JOIN signups s ON s.driving_date_id = dd.id
		WHERE dd.drive_date < ?
	`, current.StartDate.Format("2006-01-02")).Scan(&earliestStr)
	if err != nil || !earliestStr.Valid {
		return []SchoolYearInsights{}, nil
	}

	earliest, err := time.Parse("2006-01-02", earliestStr.String)
	if err != nil {
		return []SchoolYearInsights{}, nil
	}

	// Erstes historisches Schuljahr ermitteln
	var firstStartYear int
	if earliest.Month() >= time.August {
		firstStartYear = earliest.Year()
	} else {
		firstStartYear = earliest.Year() - 1
	}

	// Aktuelles Schuljahr-Startjahr ermitteln
	var currentStartYear int
	if current.StartDate.Month() >= time.August {
		currentStartYear = current.StartDate.Year()
	} else {
		currentStartYear = current.StartDate.Year() - 1
	}

	var result []SchoolYearInsights
	for y := currentStartYear - 1; y >= firstStartYear; y-- {
		sy := SchoolYear{
			Name:      fmt.Sprintf("%d/%d", y, y+1),
			StartDate: time.Date(y, time.August, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(y+1, time.July, 31, 0, 0, 0, 0, time.UTC),
		}
		insights, err := getInsightsForPeriod(sy.StartDate, sy.EndDate)
		if err != nil {
			return nil, err
		}
		result = append(result, SchoolYearInsights{
			SchoolYear: sy.Name,
			StartDate:  sy.StartDate.Format("2006-01-02"),
			EndDate:    sy.EndDate.Format("2006-01-02"),
			Insights:   insights,
		})
	}
	return result, nil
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
		       COALESCE(SUM(CASE WHEN s.car_type = 'bus' THEN 8 ELSE 4 END), 0) AS total_capacity,
		       COUNT(DISTINCT sc.child_id) AS total_children,
		       COUNT(DISTINCT s.id) AS driver_count
		FROM driving_dates dd
		LEFT JOIN signups s ON s.driving_date_id = dd.id
		LEFT JOIN signup_children sc ON sc.signup_id = s.id
		WHERE dd.drive_date >= ? AND dd.drive_date <= ?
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

// getChatMessages gibt die letzten N Chat-Nachrichten zurück (neueste zuerst)
func getChatMessages(limit int) ([]ChatMessage, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := db.Query(`
		SELECT m.id, m.user_id, u.displayname, COALESCE(u.color, ''), m.message, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.user_id
		ORDER BY m.created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []ChatMessage
	for rows.Next() {
		var msg ChatMessage
		if err := rows.Scan(&msg.ID, &msg.UserID, &msg.DisplayName, &msg.Color, &msg.Message, &msg.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}

// addChatMessage fügt eine neue Chat-Nachricht hinzu
func addChatMessage(userID int, message string) (*ChatMessage, error) {
	result, err := db.Exec(
		`INSERT INTO messages (user_id, message) VALUES (?, ?)`,
		userID, message,
	)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	var msg ChatMessage
	err = db.QueryRow(`
		SELECT m.id, m.user_id, u.displayname, COALESCE(u.color, ''), m.message, m.created_at
		FROM messages m
		JOIN users u ON u.id = m.user_id
		WHERE m.id = ?
	`, id).Scan(&msg.ID, &msg.UserID, &msg.DisplayName, &msg.Color, &msg.Message, &msg.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}
