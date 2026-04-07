package analytics

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Store persists session data and mistyped character analytics to SQLite.
type Store struct {
	db *sql.DB
	mu sync.Mutex
}

// NewStore opens (or creates) the analytics database at the given path.
func NewStore(dbPath string) (*Store, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create analytics directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open analytics database: %w", err)
	}

	s := &Store{db: db}
	if err := s.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize analytics schema: %w", err)
	}

	return s, nil
}

func (s *Store) initSchema() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS sessions (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			text        TEXT    NOT NULL,
			started_at  INTEGER NOT NULL,
			finished_at INTEGER NOT NULL,
			wpm         REAL    NOT NULL,
			accuracy    REAL    NOT NULL,
			total_chars INTEGER NOT NULL,
			correct     INTEGER NOT NULL,
			incorrect   INTEGER NOT NULL,
			corrected   INTEGER NOT NULL DEFAULT 0,
			duration_s  REAL    NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS mistyped_chars (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id  INTEGER NOT NULL REFERENCES sessions(id),
			position    INTEGER NOT NULL,
			expected    TEXT    NOT NULL,
			actual      TEXT    NOT NULL,
			timestamp_ms INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_mistyped_session ON mistyped_chars(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_mistyped_expected ON mistyped_chars(expected)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_started ON sessions(started_at)`,
		`PRAGMA journal_mode=WAL`,
		`PRAGMA synchronous=NORMAL`,
	}

	for _, q := range queries {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("schema exec failed: %w", err)
		}
	}
	return nil
}

// SessionResult holds the final stats for a completed session.
type SessionResult struct {
	Text           string
	StartedAt      time.Time
	FinishedAt     time.Time
	WPM            float64
	Accuracy       float64
	TotalChars     int
	CorrectChars   int
	IncorrectChars int
	CorrectedErrors int
	DurationSec    float64
}

// SaveSession persists a completed session and its mistyped characters.
// It writes everything in a single transaction.
func (s *Store) SaveSession(result SessionResult, log *SessionLog) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Insert session row
	res, err := tx.Exec(
		`INSERT INTO sessions (text, started_at, finished_at, wpm, accuracy, total_chars, correct, incorrect, corrected, duration_s)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		result.Text,
		result.StartedAt.Unix(),
		result.FinishedAt.Unix(),
		result.WPM,
		result.Accuracy,
		result.TotalChars,
		result.CorrectChars,
		result.IncorrectChars,
		result.CorrectedErrors,
		result.DurationSec,
	)
	if err != nil {
		return 0, fmt.Errorf("insert session: %w", err)
	}

	sessionID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get session id: %w", err)
	}

	// Batch-insert mistyped characters (only incorrect, non-backspace keystrokes)
	if log != nil {
		stmt, err := tx.Prepare(
			`INSERT INTO mistyped_chars (session_id, position, expected, actual, timestamp_ms)
			 VALUES (?, ?, ?, ?, ?)`)
		if err != nil {
			return 0, fmt.Errorf("prepare mistyped stmt: %w", err)
		}
		defer stmt.Close()

		for _, ks := range log.Keystrokes {
			if !ks.IsCorrect && !ks.IsBackspace {
				if _, err := stmt.Exec(sessionID, ks.Position, ks.Expected, ks.Actual, ks.TimestampMS); err != nil {
					return 0, fmt.Errorf("insert mistyped char: %w", err)
				}
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}

	return sessionID, nil
}

// WeakChar represents a character the user frequently mistypes.
type WeakChar struct {
	Expected   string
	TotalMiss  int
	TopWrongAs string // most common wrong character typed instead
}

// GetWeakChars returns the characters most frequently mistyped across all sessions,
// ordered by miss count descending. Limit 0 means no limit.
func (s *Store) GetWeakChars(limit int) ([]WeakChar, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	q := `SELECT expected, COUNT(*) as miss_count
		  FROM mistyped_chars
		  GROUP BY expected
		  ORDER BY miss_count DESC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query weak chars: %w", err)
	}
	defer rows.Close()

	var result []WeakChar
	for rows.Next() {
		var wc WeakChar
		if err := rows.Scan(&wc.Expected, &wc.TotalMiss); err != nil {
			return nil, fmt.Errorf("scan weak char: %w", err)
		}

		// Find the most common wrong substitution for this character
		err := s.db.QueryRow(
			`SELECT actual FROM mistyped_chars WHERE expected = ? GROUP BY actual ORDER BY COUNT(*) DESC LIMIT 1`,
			wc.Expected,
		).Scan(&wc.TopWrongAs)
		if err != nil {
			wc.TopWrongAs = "?"
		}

		result = append(result, wc)
	}

	return result, nil
}

// MistypePair represents a specific expected->actual mistype combination.
type MistypePair struct {
	Expected string
	Actual   string
	Count    int
}

// GetMistypePairs returns the most common expected->actual pairs across all sessions.
func (s *Store) GetMistypePairs(limit int) ([]MistypePair, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	q := `SELECT expected, actual, COUNT(*) as cnt
		  FROM mistyped_chars
		  GROUP BY expected, actual
		  ORDER BY cnt DESC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query mistype pairs: %w", err)
	}
	defer rows.Close()

	var result []MistypePair
	for rows.Next() {
		var mp MistypePair
		if err := rows.Scan(&mp.Expected, &mp.Actual, &mp.Count); err != nil {
			return nil, fmt.Errorf("scan mistype pair: %w", err)
		}
		result = append(result, mp)
	}
	return result, nil
}

// RecentSession is a summary row from the sessions table.
type RecentSession struct {
	ID         int64
	StartedAt  time.Time
	WPM        float64
	Accuracy   float64
	TotalChars int
	Incorrect  int
	DurationS  float64
}

// GetRecentSessions returns the N most recent sessions.
func (s *Store) GetRecentSessions(limit int) ([]RecentSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	q := `SELECT id, started_at, wpm, accuracy, total_chars, incorrect, duration_s
		  FROM sessions ORDER BY started_at DESC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("query recent sessions: %w", err)
	}
	defer rows.Close()

	var result []RecentSession
	for rows.Next() {
		var rs RecentSession
		var startedAt int64
		if err := rows.Scan(&rs.ID, &startedAt, &rs.WPM, &rs.Accuracy, &rs.TotalChars, &rs.Incorrect, &rs.DurationS); err != nil {
			return nil, fmt.Errorf("scan recent session: %w", err)
		}
		rs.StartedAt = time.Unix(startedAt, 0)
		result = append(result, rs)
	}
	return result, nil
}

// GetSessionCount returns the total number of saved sessions.
func (s *Store) GetSessionCount() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM sessions").Scan(&count)
	return count, err
}

// Close closes the database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
