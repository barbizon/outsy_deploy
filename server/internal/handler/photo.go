package handler

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/outsy/server/internal/filestore"
	"golang.org/x/image/draw"
)

const maxPhotoSize = 5 << 20  // 5 MB upload limit
const maxIconDim = 256        // resize to 256x256 max
const jpegQuality = 75        // JPEG output quality

type PhotoHandler struct {
	pool  *pgxpool.Pool
	files *filestore.Store
	safety SafetyStore
}

func NewPhotoHandler(pool *pgxpool.Pool, files *filestore.Store, safety SafetyStore) *PhotoHandler {
	return &PhotoHandler{pool: pool, files: files, safety: safety}
}

func (h *PhotoHandler) UploadSpotPhoto(w http.ResponseWriter, r *http.Request) {
	spotID := chi.URLParam(r, "spotId")
	id, err := uuid.Parse(spotID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid spot id")
		return
	}
	if !IsAdmin(r) {
		entity := AppEntityFromContext(r.Context())
		if entity == nil {
			writeError(w, http.StatusForbidden, "access denied")
			return
		}
		allowed := false
		if entity.Type == "person" {
			var ownerID *uuid.UUID
			_ = h.pool.QueryRow(r.Context(), `SELECT owner_id FROM spots WHERE id = $1`, id).Scan(&ownerID)
			if ownerID != nil && *ownerID == entity.ID {
				allowed = true
			}
		}
		if !allowed {
			writeError(w, http.StatusForbidden, "access denied")
			return
		}
	}
	h.uploadPhoto(w, r, "spots", spotID)
}

func (h *PhotoHandler) UploadPersonPhoto(w http.ResponseWriter, r *http.Request) {
	personID := chi.URLParam(r, "personId")
	id, err := uuid.Parse(personID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid person id")
		return
	}
	if !requireCallerIsPerson(w, r, id) {
		return
	}
	h.uploadPhoto(w, r, "persons", personID)
}

// UploadUserFile uploads a file for a user's service config and returns its URL.
// Admin only. Does not update any DB column — the URL is returned for the caller to store.
func (h *PhotoHandler) UploadUserFile(w http.ResponseWriter, r *http.Request) {
	if !IsAdmin(r) {
		writeError(w, http.StatusForbidden, "admin access required")
		return
	}

	userID := chi.URLParam(r, "userId")
	if _, err := uuid.Parse(userID); err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoSize)
	if err := r.ParseMultipartForm(maxPhotoSize); err != nil {
		writeError(w, http.StatusBadRequest, "file too large (max 5MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file field is required")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		writeError(w, http.StatusBadRequest, "only jpg and png files are allowed")
		return
	}

	src, _, err := image.Decode(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid image file")
		return
	}

	resized := resizeImage(src, maxIconDim)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: jpegQuality}); err != nil {
		log.Printf("encode user file error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to process image")
		return
	}

	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("users/%s/%s-custom-icon%s", userID, timestamp, ext)
	urlPath, err := h.files.SaveFile(filename, &buf)
	if err != nil {
		log.Printf("save user file error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save file")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"url": urlPath})
}

func (h *PhotoHandler) uploadPhoto(w http.ResponseWriter, r *http.Request, table, entityID string) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoSize)

	if err := r.ParseMultipartForm(maxPhotoSize); err != nil {
		writeError(w, http.StatusBadRequest, "file too large (max 5MB)")
		return
	}

	file, header, err := r.FormFile("photo")
	if err != nil {
		writeError(w, http.StatusBadRequest, "photo field is required")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		writeError(w, http.StatusBadRequest, "only jpg and png files are allowed")
		return
	}

	// Decode the uploaded image
	src, _, err := image.Decode(file)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid image file")
		return
	}

	// Resize to fit within maxIconDim x maxIconDim, preserving aspect ratio
	resized := resizeImage(src, maxIconDim)

	// Re-encode as JPEG (always — smaller file size for icons)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: jpegQuality}); err != nil {
		log.Printf("encode photo error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to process photo")
		return
	}

	filename := fmt.Sprintf("photos/%s.jpg", uuid.New().String())
	urlPath, err := h.files.SaveFile(filename, &buf)
	if err != nil {
		log.Printf("save photo error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to save photo")
		return
	}

	log.Printf("photo saved: %s (%d bytes, %dx%d)", filename, buf.Len(), resized.Bounds().Dx(), resized.Bounds().Dy())

	// A person's photo is shown to others once the team approves it.
	if !IsAdmin(r) {
		id := uuid.MustParse(entityID)
		spotID, personID := &id, (*uuid.UUID)(nil)
		if table == "persons" {
			spotID, personID = nil, &id
		}
		old, err := h.safety.AddPhoto(r.Context(), spotID, personID, urlPath)
		if err != nil {
			log.Printf("keep photo for approval: %v", err)
			writeError(w, http.StatusInternalServerError, "failed to update photo")
			return
		}
		if old != "" {
			if err := h.files.DeleteURL(old); err != nil {
				log.Printf("delete replaced photo: %v", err)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"photo_url": urlPath, "pending": true})
		return
	}

	_, err = h.pool.Exec(r.Context(),
		fmt.Sprintf(`UPDATE %s SET photo_url = $1 WHERE id = $2`, table),
		urlPath, entityID,
	)
	if err != nil {
		log.Printf("update photo_url error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to update photo")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"photo_url": urlPath})
}

// resizeImage scales src so that the longest side is at most maxDim pixels.
// If the image is already small enough, it is returned as-is.
func resizeImage(src image.Image, maxDim int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	if w <= maxDim && h <= maxDim {
		return src
	}

	var newW, newH int
	if w >= h {
		newW = maxDim
		newH = h * maxDim / w
	} else {
		newH = maxDim
		newW = w * maxDim / h
	}

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)
	return dst
}
