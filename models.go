package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// User represents a registered parent
type User struct {
	ID          int       `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayname"`
	CreatedAt   time.Time `json:"created_at"`
}

// DrivingDate represents a Monday driving slot
type DrivingDate struct {
	ID        int       `json:"id"`
	DriveDate time.Time `json:"drive_date"`
	CreatedAt time.Time `json:"created_at"`
}

// Signup represents a parent signed up for a date
type Signup struct {
	ID            int       `json:"id"`
	UserID        int       `json:"user_id"`
	DrivingDateID int       `json:"driving_date_id"`
	CreatedAt     time.Time `json:"created_at"`
}

// CalendarDay holds a driving date with its signups
type CalendarDay struct {
	Date        string   `json:"date"`
	DateID      int      `json:"date_id"`
	Drivers     []Driver `json:"drivers"`
	DriverCount int      `json:"driver_count"`
	SignedUp    bool     `json:"signed_up"`
}

// Driver holds info about a signed-up driver
type Driver struct {
	UserID      int    `json:"user_id"`
	DisplayName string `json:"displayname"`
}

// InsightRow holds per-user driving stats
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
		log.Fatalf("Failed to open DB: %v", err)
	}

	// Retry connection for Docker startup
	for i := 0; i < 15; i++ {
		err = db.Ping()
		if err == nil {
			break
		}
		log.Printf("Waiting for DB... (%d/15): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := runSchema(); err != nil {
		log.Fatalf("Failed to run schema: %v", err)
	}
	log.Println("Database connected and schema applied.")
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
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, driving_date_id)
);

CREATE INDEX IF NOT EXISTS idx_signups_user_id ON signups(user_id);
CREATE INDEX IF NOT EXISTS idx_signups_driving_date_id ON signups(driving_date_id);
CREATE INDEX IF NOT EXISTS idx_driving_dates_drive_date ON driving_dates(drive_date);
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

// createUser inserts a new user with a hashed password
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

// getUserByUsername returns a user by username, including password_hash
func getUserByUsernameWithHash(username string) (int, string, string, string, error) {
	var id int
	var uname, displayname, hash string
	err := db.QueryRow(
		`SELECT id, username, displayname, password_hash FROM users WHERE username = $1`,
		username,
	).Scan(&id, &uname, &displayname, &hash)
	return id, uname, displayname, hash, err
}

// getUserByID returns a User by ID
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

// ensureMondaysForMonth creates driving_date rows for all Mondays in the given year/month
func ensureMondaysForMonth(year, month int) error {
	firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	// find first Monday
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

// getCalendarForMonth returns all Monday dates for a month with driver info
func getCalendarForMonth(year, month, currentUserID int) ([]CalendarDay, error) {
	if err := ensureMondaysForMonth(year, month); err != nil {
		return nil, err
	}

	firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	lastDay := firstDay.AddDate(0, 1, -1)

	rows, err := db.Query(`
		SELECT dd.id, dd.drive_date,
		       u.id, u.displayname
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

	for rows.Next() {
		var dateID int
		var driveDate time.Time
		var userID sql.NullInt64
		var displayName sql.NullString

		if err := rows.Scan(&dateID, &driveDate, &userID, &displayName); err != nil {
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
		if userID.Valid {
			dayMap[dateStr].Drivers = append(dayMap[dateStr].Drivers, Driver{
				UserID:      int(userID.Int64),
				DisplayName: displayName.String,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]CalendarDay, 0, len(dayOrder))
	for _, dateStr := range dayOrder {
		day := dayMap[dateStr]
		day.DriverCount = len(day.Drivers)
		for _, d := range day.Drivers {
			if d.UserID == currentUserID {
				day.SignedUp = true
				break
			}
		}
		result = append(result, *day)
	}
	return result, nil
}

// signupForDate adds a signup for the given user and date
func signupForDate(userID, drivingDateID int) error {
	// Check capacity (max 2)
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM signups WHERE driving_date_id = $1`, drivingDateID).Scan(&count)
	if err != nil {
		return err
	}
	if count >= 2 {
		return fmt.Errorf("date is already full (2/2 drivers)")
	}
	_, err = db.Exec(
		`INSERT INTO signups (user_id, driving_date_id) VALUES ($1, $2)`,
		userID, drivingDateID,
	)
	return err
}

// removeSignup removes a signup for the given user and date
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
		return fmt.Errorf("signup not found")
	}
	return nil
}

// getInsights returns drive counts per user, ordered by most drives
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

// getAlerts returns upcoming Mondays (within next 4 weeks) that have fewer than 2 drivers
func getAlerts() ([]CalendarDay, error) {
	now := time.Now().UTC()
	// Look ahead 8 weeks
	until := now.AddDate(0, 0, 56)

	// Ensure Mondays exist for current and next month
	_ = ensureMondaysForMonth(now.Year(), int(now.Month()))
	next := now.AddDate(0, 1, 0)
	_ = ensureMondaysForMonth(next.Year(), int(next.Month()))
	nextnext := now.AddDate(0, 2, 0)
	_ = ensureMondaysForMonth(nextnext.Year(), int(nextnext.Month()))

	rows, err := db.Query(`
		SELECT dd.id, dd.drive_date, COUNT(s.id) as driver_count
		FROM driving_dates dd
		LEFT JOIN signups s ON s.driving_date_id = dd.id
		WHERE dd.drive_date >= $1 AND dd.drive_date <= $2
		GROUP BY dd.id, dd.drive_date
		HAVING COUNT(s.id) < 2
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
		if err := rows.Scan(&day.DateID, &driveDate, &day.DriverCount); err != nil {
			return nil, err
		}
		day.Date = driveDate.Format("2006-01-02")
		day.Drivers = []Driver{}
		alerts = append(alerts, day)
	}
	return alerts, rows.Err()
}
