package repository

import (
	"database/sql"
	"errors"

	"vaultfs/internal/models"
)

type FileRepo struct {
	db *sql.DB
}

func NewFileRepo(db *sql.DB) *FileRepo {
	return &FileRepo{db: db}
}

func (r *FileRepo) Create(ownerID int, filename, path string) (int, error) {
	var id int
	err := r.db.QueryRow(
		`INSERT INTO files (owner_id, filename, path) VALUES ($1, $2, $3) RETURNING id`,
		ownerID, filename, path,
	).Scan(&id)
	return id, err
}

func (r *FileRepo) ListByOwner(ownerID int) ([]models.File, error) {
	rows, err := r.db.Query(
		`SELECT id, owner_id, filename, path, created_at FROM files WHERE owner_id = $1 ORDER BY id`,
		ownerID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := make([]models.File, 0)
	for rows.Next() {
		var f models.File
		if err := rows.Scan(&f.ID, &f.OwnerID, &f.Filename, &f.Path, &f.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func (r *FileRepo) GetByID(id int) (*models.File, error) {
	f := &models.File{}
	err := r.db.QueryRow(
		`SELECT id, owner_id, filename, path, created_at FROM files WHERE id = $1`,
		id,
	).Scan(&f.ID, &f.OwnerID, &f.Filename, &f.Path, &f.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (r *FileRepo) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM files WHERE id = $1`, id)
	return err
}
