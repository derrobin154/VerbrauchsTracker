package server

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"

	"github.com/derrobin154/VerbrauchsTracker/internal/auth"
	"github.com/derrobin154/VerbrauchsTracker/internal/imaging"
)

const (
	maxUpload        = 25 << 20
	photosPerReading = 10
)

// photoStore keeps every photo as <name>.jpg and <name>_thumb.jpg.
type photoStore struct{ dir string }

func newPhotoStore(dataDir string) (photoStore, error) {
	p := photoStore{filepath.Join(dataDir, "photos")}
	return p, os.MkdirAll(p.dir, 0o750)
}

func (p photoStore) path(name string, thumb bool) string {
	if thumb {
		name += "_thumb"
	}
	return filepath.Join(p.dir, name+".jpg")
}

func (p photoStore) save(name string, full, thumb []byte) error {
	err := os.WriteFile(p.path(name, false), full, 0o640)
	if err == nil {
		err = os.WriteFile(p.path(name, true), thumb, 0o640)
	}
	if err != nil {
		p.remove(name)
	}
	return err
}

func (p photoStore) remove(name string) {
	for _, thumb := range []bool{false, true} {
		if err := os.Remove(p.path(name, thumb)); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.Warn("photo file could not be removed", "error", err)
		}
	}
}

// uploadPhoto expects a multipart form with the image in the field "photo".
func (s *Server) uploadPhoto(w http.ResponseWriter, r *http.Request) error {
	readingID, err := pathID(r)
	if err != nil {
		return err
	}
	var exists bool
	if err := s.db.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM readings WHERE id = $1)`, readingID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return errNotFound
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)
	data, err := formFile(r, "photo")
	if err != nil {
		return err
	}
	full, thumb, err := imaging.Process(data)
	switch {
	case errors.Is(err, imaging.ErrFormat):
		return apiError{Status: http.StatusUnsupportedMediaType, Code: "bad_image", Message: "Only JPEG, PNG and WebP images are supported."}
	case errors.Is(err, imaging.ErrTooLarge):
		return apiError{Status: http.StatusRequestEntityTooLarge, Code: "too_large", Message: "The image has too many pixels."}
	case err != nil:
		return err
	}
	name := auth.Token()
	if err := s.photos.save(name, full, thumb); err != nil {
		return err
	}
	var id int64
	err = pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(r.Context(), `SELECT true FROM readings WHERE id = $1 FOR UPDATE`, readingID).Scan(&ok); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(r.Context(), `SELECT count(*) FROM photos WHERE reading_id = $1`, readingID).Scan(&n); err != nil {
			return err
		}
		if n >= photosPerReading {
			return errPhotoLimit
		}
		return tx.QueryRow(r.Context(), `INSERT INTO photos (reading_id, file) VALUES ($1, $2) RETURNING id`, readingID, name).Scan(&id)
	})
	if err != nil {
		s.photos.remove(name)
		return err
	}
	return writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func formFile(r *http.Request, field string) ([]byte, error) {
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, invalid("Send the photo as multipart/form-data.")
	}
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, invalid("The form field " + field + " is missing.")
		}
		if err != nil {
			return nil, uploadError(err)
		}
		if part.FormName() == field {
			data, err := io.ReadAll(part)
			if err != nil {
				return nil, uploadError(err)
			}
			return data, nil
		}
	}
}

func uploadError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return err
	}
	return invalid("The upload is incomplete.")
}

func (s *Server) getPhoto(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var name string
	if err := s.db.QueryRow(r.Context(), `SELECT file FROM photos WHERE id = $1`, id).Scan(&name); err != nil {
		return err
	}
	f, err := os.Open(s.photos.path(name, r.URL.Query().Get("size") == "thumb"))
	if errors.Is(err, os.ErrNotExist) {
		return errNotFound
	}
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeContent(w, r, "", info.ModTime(), f)
	return nil
}

func (s *Server) deletePhoto(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return s.deleteWithPhotos(w, r, id, `SELECT file FROM photos WHERE id = $1`, `DELETE FROM photos WHERE id = $1`)
}
