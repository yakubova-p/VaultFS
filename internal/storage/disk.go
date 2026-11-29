package storage

import (
	"io"
	"os"
	"path/filepath"
)

type Disk struct {
	dir string
}

func NewDisk(dir string) (*Disk, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Disk{dir: dir}, nil
}

func (d *Disk) Save(filename string, src io.Reader) (string, error) {
	path := filepath.Join(d.dir, filename)
	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return "", err
	}
	return path, nil
}

func (d *Disk) Open(path string) (*os.File, error) {
	return os.Open(path)
}

func (d *Disk) Remove(path string) error {
	return os.Remove(path)
}
