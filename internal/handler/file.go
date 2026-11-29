package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"vaultfs/internal/service"
)

type FileHandler struct {
	files *service.FileService
}

func NewFileHandler(files *service.FileService) *FileHandler {
	return &FileHandler{files: files}
}

func (h *FileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "bad multipart")
		return
	}

	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file required")
		return
	}
	defer file.Close()

	f, err := h.files.Upload(UserID(r), hdr.Filename, file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "cannot save file")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":       f.ID,
		"filename": f.Filename,
	})
}

func (h *FileHandler) List(w http.ResponseWriter, r *http.Request) {
	files, err := h.files.List(UserID(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}

	type item struct {
		ID        int    `json:"id"`
		Filename  string `json:"filename"`
		CreatedAt string `json:"created_at"`
	}
	list := make([]item, 0, len(files))
	for _, f := range files {
		list = append(list, item{
			ID:        f.ID,
			Filename:  f.Filename,
			CreatedAt: f.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad id")
		return
	}

	meta, fh, err := h.files.OpenForOwner(id, UserID(r))
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if errors.Is(err, service.ErrForbidden) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer fh.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, meta.Filename))
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = io.Copy(w, fh)
}

func (h *FileHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad id")
		return
	}

	err = h.files.Delete(id, UserID(r))
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if errors.Is(err, service.ErrForbidden) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
