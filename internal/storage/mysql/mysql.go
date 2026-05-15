package mysql

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/yashlt224/url-shortener/internal/config"
	"github.com/yashlt224/url-shortener/internal/storage"
)

type MySQL struct {
	db *sql.DB
}

// New initializes a new MySQL storage instance with the provided configuration.
func New(cfg *config.Config) (*MySQL, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		cfg.DB.User,
		cfg.DB.Password,
		cfg.DB.Host,
		cfg.DB.Port,
		cfg.DB.Name,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &MySQL{db: db}, nil
}

// func (m *MySQL) CreateShortURL(originalURL, shortCode string) (int64, error)
// func (m *MySQL) ... — this is the receiver. It's what makes CreateShortURL a method on *MySQL rather than a standalone function. You call it like:

// id, err := storage.CreateShortURL("https://google.com", "abc123")

func (m *MySQL) CreateShortURL(originalURL, shortCode string) (int64, error) {
	stmt, err := m.db.Prepare("INSERT INTO urls (short_code, original_url) VALUES (?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(shortCode, originalURL)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (m *MySQL) GetByCode(shortCode string) (storage.URL, error) {
	stmt, err := m.db.Prepare("SELECT id, short_code, original_url, click_count, created_at FROM urls WHERE short_code = ? LIMIT 1")
	if err != nil {
		return storage.URL{}, err
	}
	defer stmt.Close()

	var u storage.URL
	// QueryRow is used when you expect a single row result. It executes the query and returns a single row, which you can then scan into your variables. If no rows are returned, it will return sql.ErrNoRows.
	err = stmt.QueryRow(shortCode).Scan(&u.ID, &u.ShortCode, &u.OriginalURL, &u.ClickCount, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return storage.URL{}, fmt.Errorf("short code not found: %s", shortCode)
		}
		return storage.URL{}, err
	}

	return u, nil
}

func (m *MySQL) GetStats(shortCode string) (storage.URL, error) {
	return m.GetByCode(shortCode)
}

func (m *MySQL) IncrementClick(shortCode string) error {
	_, err := m.db.Exec("UPDATE urls SET click_count = click_count + 1 WHERE short_code = ?", shortCode)
	return err
}
