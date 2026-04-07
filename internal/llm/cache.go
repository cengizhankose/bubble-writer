package llm

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// TextCache provides caching functionality for generated texts
type TextCache struct {
	db      *sql.DB
	mu      sync.RWMutex
	path    string
	stopC   chan struct{}
}

// NewTextCache creates a new text cache with the given database path
func NewTextCache(dbPath string) (*TextCache, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	// Open database
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open cache database: %w", err)
	}

	cache := &TextCache{
		db:    db,
		path:  dbPath,
		stopC: make(chan struct{}),
	}

	// Initialize database schema
	if err := cache.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize cache schema: %w", err)
	}

	// Start cleanup goroutine
	go cache.startCleanup()

	return cache, nil
}

// initSchema creates the database schema
func (c *TextCache) initSchema() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS cached_texts (
			id TEXT PRIMARY KEY,
			text TEXT NOT NULL,
			options TEXT NOT NULL,
			model TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			expires_at INTEGER NOT NULL,
			usage TEXT,
			tags TEXT,
			access_count INTEGER DEFAULT 0,
			last_accessed INTEGER
		)`,
		`CREATE INDEX IF NOT EXISTS idx_expires_at ON cached_texts(expires_at)`,
		`CREATE INDEX IF NOT EXISTS idx_created_at ON cached_texts(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_access_count ON cached_texts(access_count)`,
		`CREATE INDEX IF NOT EXISTS idx_tags ON cached_texts(tags)`,
		`PRAGMA journal_mode=WAL`,
		`PRAGMA synchronous=NORMAL`,
		`PRAGMA cache_size=1000`,
	}

	for _, query := range queries {
		if _, err := c.db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute schema query: %w", err)
		}
	}

	return nil
}

// Put stores a text in the cache
func (c *TextCache) Put(text *CachedText) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	optionsJSON, err := json.Marshal(text.Options)
	if err != nil {
		return fmt.Errorf("failed to marshal options: %w", err)
	}

	usageJSON, err := json.Marshal(text.Usage)
	if err != nil {
		return fmt.Errorf("failed to marshal usage: %w", err)
	}

	tagsJSON, err := json.Marshal(text.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	query := `INSERT OR REPLACE INTO cached_texts
		(id, text, options, model, created_at, expires_at, usage, tags, access_count, last_accessed)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = c.db.Exec(query,
		text.ID,
		text.Text,
		optionsJSON,
		text.Model,
		text.CreatedAt.Unix(),
		text.ExpiresAt.Unix(),
		usageJSON,
		tagsJSON,
		1,
		time.Now().Unix(),
	)

	return err
}

// Get retrieves a text by ID
func (c *TextCache) Get(id string) (*CachedText, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.getUnlocked(id)
}

// getUnlocked retrieves a text by ID without acquiring a lock (caller must hold lock)
func (c *TextCache) getUnlocked(id string) (*CachedText, error) {
	query := `SELECT text, options, model, created_at, expires_at, usage, tags, access_count, last_accessed
		FROM cached_texts WHERE id = ? AND expires_at > ?`

	var (
		text         string
		optionsJSON  string
		model        string
		createdAt    int64
		expiresAt    int64
		usageJSON    string
		tagsJSON     string
		accessCount  int
		lastAccessed int64
	)

	err := c.db.QueryRow(query, id, time.Now().Unix()).Scan(
		&text,
		&optionsJSON,
		&model,
		&createdAt,
		&expiresAt,
		&usageJSON,
		&tagsJSON,
		&accessCount,
		&lastAccessed,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, fmt.Errorf("failed to query cached text: %w", err)
	}

	// Parse JSON fields
	var options TextGenerationOptions
	if err := json.Unmarshal([]byte(optionsJSON), &options); err != nil {
		return nil, fmt.Errorf("failed to unmarshal options: %w", err)
	}

	var usage Usage
	if err := json.Unmarshal([]byte(usageJSON), &usage); err != nil {
		return nil, fmt.Errorf("failed to unmarshal usage: %w", err)
	}

	var tags []string
	if err := json.Unmarshal([]byte(tagsJSON), &tags); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
	}

	// Update access count and last accessed time
	go c.updateAccess(id)

	return &CachedText{
		ID:        id,
		Text:      text,
		Options:   options,
		Model:     model,
		CreatedAt: time.Unix(createdAt, 0),
		ExpiresAt: time.Unix(expiresAt, 0),
		Usage:     usage,
		Tags:      tags,
	}, nil
}

// GetByOptions retrieves a text that matches the given options
func (c *TextCache) GetByOptions(opts TextGenerationOptions) *CachedText {
	c.mu.RLock()
	defer c.mu.RUnlock()

	optionsJSON, err := json.Marshal(opts)
	if err != nil {
		return nil
	}

	query := `SELECT id FROM cached_texts
		WHERE options = ? AND expires_at > ?
		ORDER BY access_count DESC, created_at DESC LIMIT 1`

	var id string
	err = c.db.QueryRow(query, string(optionsJSON), time.Now().Unix()).Scan(&id)
	if err != nil {
		return nil // Not found or error
	}

	// Get full text (already holding RLock, use unlocked version)
	text, err := c.getUnlocked(id)
	if err != nil {
		return nil
	}

	return text
}

// GetRandom retrieves a random cached text
func (c *TextCache) GetRandom() *CachedText {
	c.mu.RLock()
	defer c.mu.RUnlock()

	query := `SELECT id FROM cached_texts
		WHERE expires_at > ?
		ORDER BY RANDOM() LIMIT 1`

	var id string
	err := c.db.QueryRow(query, time.Now().Unix()).Scan(&id)
	if err != nil {
		return nil // No texts available
	}

	// Get full text (already holding RLock, use unlocked version)
	text, err := c.getUnlocked(id)
	if err != nil {
		return nil
	}

	return text
}

// GetAll retrieves all cached texts
func (c *TextCache) GetAll() ([]*CachedText, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	query := `SELECT id, text, options, model, created_at, expires_at, usage, tags, access_count, last_accessed
		FROM cached_texts WHERE expires_at > ? ORDER BY created_at DESC`

	rows, err := c.db.Query(query, time.Now().Unix())
	if err != nil {
		return nil, fmt.Errorf("failed to query cached texts: %w", err)
	}
	defer rows.Close()

	var texts []*CachedText

	for rows.Next() {
		var (
			id           string
			text         string
			optionsJSON  string
			model        string
			createdAt    int64
			expiresAt    int64
			usageJSON    string
			tagsJSON     string
			accessCount  int
			lastAccessed int64
		)

		if err := rows.Scan(&id, &text, &optionsJSON, &model, &createdAt, &expiresAt,
			&usageJSON, &tagsJSON, &accessCount, &lastAccessed); err != nil {
			return nil, fmt.Errorf("failed to scan cached text: %w", err)
		}

		// Parse JSON fields
		var options TextGenerationOptions
		if err := json.Unmarshal([]byte(optionsJSON), &options); err != nil {
			continue // Skip invalid entries
		}

		var usage Usage
		if err := json.Unmarshal([]byte(usageJSON), &usage); err != nil {
			continue // Skip invalid entries
		}

		var tags []string
		if err := json.Unmarshal([]byte(tagsJSON), &tags); err != nil {
			continue // Skip invalid entries
		}

		texts = append(texts, &CachedText{
			ID:        id,
			Text:      text,
			Options:   options,
			Model:     model,
			CreatedAt: time.Unix(createdAt, 0),
			ExpiresAt: time.Unix(expiresAt, 0),
			Usage:     usage,
			Tags:      tags,
		})
	}

	return texts, nil
}

// GetTextIDs returns all text IDs
func (c *TextCache) GetTextIDs() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	query := `SELECT id FROM cached_texts WHERE expires_at > ? ORDER BY created_at DESC`

	rows, err := c.db.Query(query, time.Now().Unix())
	if err != nil {
		return nil
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}

	return ids
}

// Delete removes a text from the cache
func (c *TextCache) Delete(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, err := c.db.Exec("DELETE FROM cached_texts WHERE id = ?", id)
	return err
}

// Clear removes all texts from the cache
func (c *TextCache) Clear() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, err := c.db.Exec("DELETE FROM cached_texts")
	return err
}

// Stats returns cache statistics
func (c *TextCache) Stats() (count int, size int64, err error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Get count
	err = c.db.QueryRow("SELECT COUNT(*) FROM cached_texts WHERE expires_at > ?",
		time.Now().Unix()).Scan(&count)
	if err != nil {
		return 0, 0, err
	}

	// Get size by checking file size
	fileInfo, err := os.Stat(c.path)
	if err != nil {
		return count, 0, nil // Return count even if size check fails
	}

	return count, fileInfo.Size(), nil
}

// updateAccess updates the access count and last accessed time for a text
func (c *TextCache) updateAccess(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, err := c.db.Exec(`UPDATE cached_texts
		SET access_count = access_count + 1, last_accessed = ?
		WHERE id = ?`, time.Now().Unix(), id)
	// Access count update failure is non-fatal
	_ = err
}

// startCleanup starts a background goroutine to clean expired entries
func (c *TextCache) startCleanup() {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanupExpired()
		case <-c.stopC:
			return
		}
	}
}

// cleanupExpired removes expired entries from the cache
func (c *TextCache) cleanupExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, _ = c.db.Exec("DELETE FROM cached_texts WHERE expires_at < ?", time.Now().Unix())
}

// Close stops the cleanup goroutine and closes the cache database
func (c *TextCache) Close() error {
	close(c.stopC)
	return c.db.Close()
}

// Backup creates a backup of the cache
func (c *TextCache) Backup(backupPath string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Read the database file
	data, err := os.ReadFile(c.path)
	if err != nil {
		return fmt.Errorf("failed to read cache database: %w", err)
	}

	// Write backup
	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write backup: %w", err)
	}

	return nil
}

// Restore restores a cache from a backup
func (c *TextCache) Restore(backupPath string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Close current database
	c.db.Close()

	// Copy backup file
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
	}

	if err := os.WriteFile(c.path, data, 0644); err != nil {
		return fmt.Errorf("failed to restore backup: %w", err)
	}

	// Reopen database
	db, err := sql.Open("sqlite3", c.path)
	if err != nil {
		return fmt.Errorf("failed to reopen cache database: %w", err)
	}

	c.db = db
	return nil
}

// GetCacheInfo returns detailed cache information
func (c *TextCache) GetCacheInfo() (*CacheInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	info := &CacheInfo{}

	// Total count
	err := c.db.QueryRow("SELECT COUNT(*) FROM cached_texts").Scan(&info.TotalCount)
	if err != nil {
		return nil, err
	}

	// Active count (not expired)
	err = c.db.QueryRow("SELECT COUNT(*) FROM cached_texts WHERE expires_at > ?",
		time.Now().Unix()).Scan(&info.ActiveCount)
	if err != nil {
		return nil, err
	}

	// Expired count
	info.ExpiredCount = info.TotalCount - info.ActiveCount

	// Most recent creation
	var latest int64
	err = c.db.QueryRow("SELECT MAX(created_at) FROM cached_texts").Scan(&latest)
	if err != nil {
		info.LastCreated = time.Time{}
	} else {
		info.LastCreated = time.Unix(latest, 0)
	}

	// Total access count
	err = c.db.QueryRow("SELECT SUM(access_count) FROM cached_texts").Scan(&info.TotalAccesses)
	if err != nil {
		info.TotalAccesses = 0
	}

	// Most accessed text
	var mostAccessed int
	err = c.db.QueryRow("SELECT MAX(access_count) FROM cached_texts").Scan(&mostAccessed)
	if err != nil {
		info.MostAccessedCount = 0
	} else {
		info.MostAccessedCount = mostAccessed
	}

	// File size
	fileInfo, err := os.Stat(c.path)
	if err != nil {
		info.CacheSize = 0
	} else {
		info.CacheSize = fileInfo.Size()
	}

	return info, nil
}

// CacheInfo contains cache statistics and information
type CacheInfo struct {
	TotalCount          int       `json:"total_count"`
	ActiveCount         int       `json:"active_count"`
	ExpiredCount        int       `json:"expired_count"`
	LastCreated         time.Time `json:"last_created"`
	TotalAccesses       int64     `json:"total_accesses"`
	MostAccessedCount   int       `json:"most_accessed_count"`
	CacheSize           int64     `json:"cache_size"`
}