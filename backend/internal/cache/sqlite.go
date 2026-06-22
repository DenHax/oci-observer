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
	CREATE TABLE IF NOT EXISTS tag_index (
		id INTEGER PRIMARY KEY,
		repo TEXT NOT NULL,
		tag TEXT NOT NULL,
		manifest_digest TEXT NOT NULL,
		media_type TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_ti_repo_tag ON tag_index(repo, tag);
	CREATE INDEX IF NOT EXISTS idx_ti_digest ON tag_index(manifest_digest);

	CREATE TABLE IF NOT EXISTS manifest_layers (
		id INTEGER PRIMARY KEY,
		manifest_digest TEXT NOT NULL,
		layer_digest TEXT NOT NULL,
		layer_order INTEGER NOT NULL,
		size INTEGER,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_ml_manifest ON manifest_layers(manifest_digest);
	CREATE INDEX IF NOT EXISTS idx_ml_layer ON manifest_layers(layer_digest);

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
	CREATE INDEX IF NOT EXISTS idx_fi_layer ON file_index(layer_digest);
	CREATE INDEX IF NOT EXISTS idx_fi_path ON file_index(path);
	`

	_, err := s.db.Exec(schema)
	return err
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

type TagEntry struct {
	ID             int64
	Repo           string
	Tag            string
	ManifestDigest string
	MediaType      string
	CreatedAt      time.Time
}

func (s *SQLite) UpsertTagIndex(ctx context.Context, repo, tag, manifestDigest, mediaType string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO tag_index (repo, tag, manifest_digest, media_type)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(repo, tag) DO UPDATE SET
			manifest_digest = excluded.manifest_digest,
			media_type = excluded.media_type,
			created_at = CURRENT_TIMESTAMP
	`, repo, tag, manifestDigest, mediaType)
	return err
}

func (s *SQLite) GetManifestDigest(ctx context.Context, repo, tag string) (string, error) {
	var digest string
	err := s.db.QueryRowContext(ctx, `
		SELECT manifest_digest FROM tag_index WHERE repo = ? AND tag = ?
	`, repo, tag).Scan(&digest)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return digest, err
}

func (s *SQLite) GetOldTags(ctx context.Context, threshold time.Time) ([]TagEntry, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, repo, tag, manifest_digest, media_type, created_at
		FROM tag_index
		WHERE created_at < ?
	`, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []TagEntry
	for rows.Next() {
		var t TagEntry
		if err := rows.Scan(&t.ID, &t.Repo, &t.Tag, &t.ManifestDigest, &t.MediaType, &t.CreatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, nil
}

func (s *SQLite) DeleteTagIndex(ctx context.Context, manifestDigest string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM tag_index WHERE manifest_digest = ?`, manifestDigest)
	return err
}

func (s *SQLite) DeleteTagIndexByRepoTag(ctx context.Context, repo, tag string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM tag_index WHERE repo = ? AND tag = ?`, repo, tag)
	return err
}

type ManifestLayer struct {
	ID              int64
	ManifestDigest  string
	LayerDigest     string
	LayerOrder      int
	Size            int64
	CreatedAt       time.Time
}

func (s *SQLite) InsertManifestLayer(ctx context.Context, manifestDigest, layerDigest string, order int, size int64) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO manifest_layers (manifest_digest, layer_digest, layer_order, size)
		VALUES (?, ?, ?, ?)
	`, manifestDigest, layerDigest, order, size)
	return err
}

func (s *SQLite) GetManifestLayers(ctx context.Context, manifestDigest string) ([]ManifestLayer, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, manifest_digest, layer_digest, layer_order, size, created_at
		FROM manifest_layers
		WHERE manifest_digest = ?
		ORDER BY layer_order
	`, manifestDigest)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var layers []ManifestLayer
	for rows.Next() {
		var l ManifestLayer
		if err := rows.Scan(&l.ID, &l.ManifestDigest, &l.LayerDigest, &l.LayerOrder, &l.Size, &l.CreatedAt); err != nil {
			return nil, err
		}
		layers = append(layers, l)
	}
	return layers, nil
}

func (s *SQLite) GetLayerDigestByOrder(ctx context.Context, manifestDigest string, order int) (string, int64, error) {
	var digest string
	var size int64
	err := s.db.QueryRowContext(ctx, `
		SELECT layer_digest, size FROM manifest_layers
		WHERE manifest_digest = ? AND layer_order = ?
	`, manifestDigest, order).Scan(&digest, &size)
	return digest, size, err
}

func (s *SQLite) GetAllLayerDigests(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT layer_digest FROM manifest_layers`)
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

func (s *SQLite) DeleteManifestLayers(ctx context.Context, manifestDigest string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM manifest_layers WHERE manifest_digest = ?`, manifestDigest)
	return err
}

func (s *SQLite) GetOldManifestLayers(ctx context.Context, threshold time.Time) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT manifest_digest FROM manifest_layers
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

func (s *SQLite) GetAllManifestDigests(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT manifest_digest FROM manifest_layers`)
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
