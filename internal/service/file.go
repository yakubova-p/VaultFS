package service

import (
	"errors"
	"io"
	"os"

	"vaultfs/internal/models"
	"vaultfs/internal/repository"
	"vaultfs/internal/storage"
)

type FileService struct {
	files   *repository.FileRepo
	storage *storage.Disk
}

func NewFileService(files *repository.FileRepo, disk *storage.Disk) *FileService {
	return &FileService{files: files, storage: disk}
}

func (s *FileService) Upload(ownerID int, filename string, src io.Reader) (*models.File, error) {
	path, err := s.storage.Save(filename, src)
	if err != nil {
		return nil, err
	}

	id, err := s.files.Create(ownerID, filename, path)
	if err != nil {
		_ = s.storage.Remove(path)
		return nil, err
	}

	return &models.File{ID: id, OwnerID: ownerID, Filename: filename, Path: path}, nil
}

func (s *FileService) List(ownerID int) ([]models.File, error) {
	return s.files.ListByOwner(ownerID)
}

func (s *FileService) OpenForOwner(fileID, ownerID int) (*models.File, *os.File, error) {
	f, err := s.getOwned(fileID, ownerID)
	if err != nil {
		return nil, nil, err
	}

	fh, err := s.storage.Open(f.Path)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	return f, fh, nil
}

func (s *FileService) Delete(fileID, ownerID int) error {
	f, err := s.getOwned(fileID, ownerID)
	if err != nil {
		return err
	}
	if err = s.files.Delete(fileID); err != nil {
		return err
	}
	_ = s.storage.Remove(f.Path)
	return nil
}

func (s *FileService) getOwned(fileID, ownerID int) (*models.File, error) {
	f, err := s.files.GetByID(fileID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if f.OwnerID != ownerID {
		return nil, ErrForbidden
	}
	return f, nil
}
