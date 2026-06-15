package cache

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type SQLite struct {
	db *sql.DB
}

func NewSQLite(dbPath string) (*SQLite, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping sqlite: %w", err)
	}

	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("PRAGMA busy_timeout=5000")
	db.Exec("PRAGMA synchronous=NORMAL")
	db.Exec("PRAGMA foreign_keys=ON")

	s := &SQLite{db: db}
	if err := s.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to init schema: %w", err)
	}

	return s, nil
}

func (s *SQLite) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS image_layers (
		id INTEGER PRIMARY KEY,
		image TEXT NOT NULL,
		layer_digest TEXT NOT NULL,
		layer_order INTEGER NOT NULL,
		size INTEGER,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_image_layers_image ON image_layers(image);
	CREATE INDEX IF NOT EXISTS idx_image_layers_digest ON image_layers(layer_digest);

	CREATE TABLE IF NOT EXISTS file_index (
		id INTEGER PRIMARY KEY,
		layer_digest TEXT NOT NULL,
		path TEXT NOT NULL,
		file_type TEXT,
		size INTEGER,
		mode INTEGER,
		linkname TEXT DEFAULT '',
		uid INTEGER DEFAULT 0,
		gid INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_file_index_layer ON file_index(layer_digest);
	CREATE INDEX IF NOT EXISTS idx_file_index_path ON file_index(path);

	CREATE TABLE IF NOT EXISTS layer_stats_cache (
		id INTEGER PRIMARY KEY,
		image TEXT NOT NULL UNIQUE,
		layer_digest_hash TEXT NOT NULL,
		result_json TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS layers_usage_cache (
		id INTEGER PRIMARY KEY,
		repo TEXT NOT NULL UNIQUE,
		result_json TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := s.db.Exec(schema)
	return err
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

type ImageLayer struct {
	ID          int64
	Image       string
	LayerDigest string
	LayerOrder  int
	Size        int64
	CreatedAt   time.Time
}

func (s *SQLite) InsertImageLayer(ctx context.Context, img, digest string, order int, size int64) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO image_layers (image, layer_digest, layer_order, size)
		VALUES (?, ?, ?, ?)
	`, img, digest, order, size)
	return err
}

func (s *SQLite) GetImageLayers(ctx context.Context, image string) ([]ImageLayer, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, image, layer_digest, layer_order, size, created_at
		FROM image_layers
		WHERE image = ?
		ORDER BY layer_order
	`, image)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var layers []ImageLayer
	for rows.Next() {
		var l ImageLayer
		if err := rows.Scan(&l.ID, &l.Image, &l.LayerDigest, &l.LayerOrder, &l.Size, &l.CreatedAt); err != nil {
			return nil, err
		}
		layers = append(layers, l)
	}
	return layers, nil
}

func (s *SQLite) GetLayerDigestByOrder(ctx context.Context, image string, order int) (string, int64, error) {
	var digest string
	var size int64
	err := s.db.QueryRowContext(ctx, `
		SELECT layer_digest, size FROM image_layers
		WHERE image = ? AND layer_order = ?
	`, image, order).Scan(&digest, &size)
	return digest, size, err
}

func (s *SQLite) GetAllLayerDigests(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT layer_digest FROM image_layers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var digests []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		digests = append(digests, d)
	}
	return digests, nil
}

func (s *SQLite) GetAllImages(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT image FROM image_layers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []string
	for rows.Next() {
		var i string
		if err := rows.Scan(&i); err != nil {
			return nil, err
		}
		images = append(images, i)
	}
	return images, nil
}

type FileEntry struct {
	ID          int64
	LayerDigest string
	Path        string
	FileType    string
	Size        int64
	Mode        int64
	Linkname    string
	Uid         int
	Gid         int
	CreatedAt   time.Time
}

func (s *SQLite) InsertFileEntry(ctx context.Context, digest, path, fileType string, size, mode int64, linkname string, uid, gid int) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO file_index (layer_digest, path, file_type, size, mode, linkname, uid, gid)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, digest, path, fileType, size, mode, linkname, uid, gid)
	return err
}

type FileEntryInput struct {
	Path     string
	FileType string
	Size     int64
	Mode     int64
	Linkname string
	Uid      int
	Gid      int
}

func (s *SQLite) InsertFileEntriesBatch(ctx context.Context, digest string, entries []FileEntryInput) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO file_index (layer_digest, path, file_type, size, mode, linkname, uid, gid)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, e := range entries {
		if _, err := stmt.ExecContext(ctx, digest, e.Path, e.FileType, e.Size, e.Mode, e.Linkname, e.Uid, e.Gid); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *SQLite) CountFilesByLayer(ctx context.Context, digest string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM file_index
		WHERE layer_digest = ? AND file_type != 'directory'
	`, digest).Scan(&count)
	return count, err
}

func (s *SQLite) GetFilesByLayer(ctx context.Context, digest string) ([]FileEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, layer_digest, path, file_type, size, mode, linkname, uid, gid, created_at
		FROM file_index
		WHERE layer_digest = ?
		ORDER BY path
	`, digest)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []FileEntry
	for rows.Next() {
		var f FileEntry
		if err := rows.Scan(&f.ID, &f.LayerDigest, &f.Path, &f.FileType, &f.Size, &f.Mode, &f.Linkname, &f.Uid, &f.Gid, &f.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

func (s *SQLite) GetFileByPath(ctx context.Context, digest, path string) (*FileEntry, error) {
	var f FileEntry
	err := s.db.QueryRowContext(ctx, `
		SELECT id, layer_digest, path, file_type, size, mode, linkname, uid, gid, created_at
		FROM file_index
		WHERE layer_digest = ? AND path = ?
	`, digest, path).Scan(&f.ID, &f.LayerDigest, &f.Path, &f.FileType, &f.Size, &f.Mode, &f.Linkname, &f.Uid, &f.Gid, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (s *SQLite) GetFilesByPathPrefix(ctx context.Context, digest, prefix string) ([]FileEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, layer_digest, path, file_type, size, mode, linkname, uid, gid, created_at
		FROM file_index
		WHERE layer_digest = ? AND path LIKE ?
		ORDER BY path
	`, digest, prefix+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []FileEntry
	for rows.Next() {
		var f FileEntry
		if err := rows.Scan(&f.ID, &f.LayerDigest, &f.Path, &f.FileType, &f.Size, &f.Mode, &f.Linkname, &f.Uid, &f.Gid, &f.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, nil
}

func (s *SQLite) GetOldImages(ctx context.Context, threshold time.Time) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT image FROM image_layers
		WHERE created_at < ?
	`, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []string
	for rows.Next() {
		var i string
		if err := rows.Scan(&i); err != nil {
			return nil, err
		}
		images = append(images, i)
	}
	return images, nil
}

type CachedLayerStats struct {
	ID              int64
	Image           string
	LayerDigestHash string
	ResultJSON      string
	CreatedAt       time.Time
}

func (s *SQLite) GetLayerStatsCache(ctx context.Context, image string) (*CachedLayerStats, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, image, layer_digest_hash, result_json, created_at
		FROM layer_stats_cache
		WHERE image = ?
	`, image)
	var c CachedLayerStats
	err := row.Scan(&c.ID, &c.Image, &c.LayerDigestHash, &c.ResultJSON, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *SQLite) SetLayerStatsCache(ctx context.Context, image, digestHash, resultJSON string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO layer_stats_cache (image, layer_digest_hash, result_json)
		VALUES (?, ?, ?)
		ON CONFLICT(image) DO UPDATE SET
			layer_digest_hash = excluded.layer_digest_hash,
			result_json = excluded.result_json,
			created_at = CURRENT_TIMESTAMP
	`, image, digestHash, resultJSON)
	return err
}

func (s *SQLite) DeleteLayerStatsCache(ctx context.Context, image string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM layer_stats_cache WHERE image = ?`, image)
	return err
}

func (s *SQLite) GetLayersUsageCache(ctx context.Context, repo string) ([]byte, error) {
	var result string
	err := s.db.QueryRowContext(ctx, `SELECT result_json FROM layers_usage_cache WHERE repo = ? AND created_at > datetime('now', '-5 minutes')`, repo).Scan(&result)
	if err != nil {
		return nil, err
	}
	return []byte(result), nil
}

func (s *SQLite) SetLayersUsageCache(ctx context.Context, repo string, data []byte) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO layers_usage_cache (repo, result_json) VALUES (?, ?)
		ON CONFLICT(repo) DO UPDATE SET result_json = excluded.result_json, created_at = CURRENT_TIMESTAMP
	`, repo, string(data))
	return err
}

func (s *SQLite) DeleteLayersUsageCache(ctx context.Context, repo string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM layers_usage_cache WHERE repo = ?`, repo)
	return err
}

func (s *SQLite) GetOldLayersUsageCaches(ctx context.Context, threshold time.Time) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT repo FROM layers_usage_cache WHERE created_at < ?`, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var repos []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		repos = append(repos, r)
	}
	return repos, nil
}

func (s *SQLite) GetOldLayerStatsCaches(ctx context.Context, threshold time.Time) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT image FROM layer_stats_cache
		WHERE created_at < ?
	`, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []string
	for rows.Next() {
		var i string
		if err := rows.Scan(&i); err != nil {
			return nil, err
		}
		images = append(images, i)
	}
	return images, nil
}

func (s *SQLite) DeleteImageLayers(ctx context.Context, image string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM image_layers WHERE image = ?`, image)
	return err
}

func (s *SQLite) GetOldFileEntries(ctx context.Context, threshold time.Time) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT layer_digest FROM file_index
		WHERE created_at < ?
	`, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var digests []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		digests = append(digests, d)
	}
	return digests, nil
}

func (s *SQLite) DeleteFileEntriesByLayer(ctx context.Context, digest string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM file_index WHERE layer_digest = ?`, digest)
	return err
}
