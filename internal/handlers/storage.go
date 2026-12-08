package handlers

import (
	"io"
	"net/http"
	"strings"

	"tutto3d-api/internal/middleware"
	"tutto3d-api/internal/storage"
)

const maxUploadSize = 10 << 20 // 10 MB

var allowedImageMIMEs = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
	"image/gif":  true,
	"image/avif": true,
}

type StorageHandler struct {
	client      storage.StorageClient
	adminAPIKey string
}

func NewStorageHandler(client storage.StorageClient, adminAPIKey string) *StorageHandler {
	return &StorageHandler{
		client:      client,
		adminAPIKey: adminAPIKey,
	}
}

func (h *StorageHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/storage/files", middleware.RequireAdminKey(h.adminAPIKey, h.ListFiles))
	mux.HandleFunc("POST /api/storage/upload", middleware.RequireAdminKey(h.adminAPIKey, h.UploadFile))
	mux.HandleFunc("DELETE /api/storage/files/{name}", middleware.RequireAdminKey(h.adminAPIKey, h.DeleteFile))
}

func (h *StorageHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	if !h.client.IsConfigured() {
		writeJSON(w, http.StatusOK, map[string]any{
			"configured": false,
			"bucket":     h.client.Bucket(),
			"files":      []storage.StorageFile{},
		})
		return
	}

	files, err := h.client.ListFiles(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"configured": true,
		"bucket":     h.client.Bucket(),
		"files":      files,
	})
}

func (h *StorageHandler) UploadFile(w http.ResponseWriter, r *http.Request) {
	if !h.client.IsConfigured() {
		writeError(w, http.StatusServiceUnavailable, "Supabase Storage is not configured (set SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY)")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize+1024)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "file too large or invalid multipart form (max 10MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing 'file' form field")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read uploaded file")
		return
	}
	if int64(len(data)) > maxUploadSize {
		writeError(w, http.StatusRequestEntityTooLarge, "file exceeds 10MB limit")
		return
	}

	detectedMIME := http.DetectContentType(data)
	headerMIME := strings.ToLower(strings.TrimSpace(header.Header.Get("Content-Type")))
	mimeType := detectedMIME
	if allowedImageMIMEs[headerMIME] {
		mimeType = headerMIME
	}
	if !allowedImageMIMEs[mimeType] {
		writeError(w, http.StatusBadRequest, "only JPEG, PNG, WEBP, GIF, and AVIF images are allowed")
		return
	}

	uploaded, err := h.client.UploadFile(r.Context(), header.Filename, mimeType, data)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, uploaded)
}

func (h *StorageHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	if !h.client.IsConfigured() {
		writeError(w, http.StatusServiceUnavailable, "Supabase Storage is not configured")
		return
	}

	name := strings.TrimSpace(r.PathValue("name"))
	if name == "" {
		writeError(w, http.StatusBadRequest, "file name is required")
		return
	}

	if err := h.client.DeleteFile(r.Context(), name); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
