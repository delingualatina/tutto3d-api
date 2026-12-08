package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"tutto3d-api/internal/models"
)

type StorageFile struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	MimeType  string `json:"mimeType,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type StorageClient interface {
	IsConfigured() bool
	Bucket() string
	EnsureBucket(ctx context.Context) error
	ListFiles(ctx context.Context) ([]StorageFile, error)
	UploadFile(ctx context.Context, originalName, contentType string, data []byte) (*StorageFile, error)
	DeleteFile(ctx context.Context, name string) error
}

type SupabaseStorage struct {
	baseURL    string
	serviceKey string
	bucket     string
	httpClient *http.Client
}

func NewSupabaseStorage(baseURL, serviceKey, bucket string) *SupabaseStorage {
	if bucket == "" {
		bucket = "products"
	}
	return &SupabaseStorage{
		baseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		serviceKey: strings.TrimSpace(serviceKey),
		bucket:     bucket,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *SupabaseStorage) IsConfigured() bool {
	return s.baseURL != "" && s.serviceKey != "" && s.bucket != ""
}

func (s *SupabaseStorage) Bucket() string {
	return s.bucket
}

func (s *SupabaseStorage) PublicURL(name string) string {
	return fmt.Sprintf("%s/storage/v1/object/public/%s/%s", s.baseURL, url.PathEscape(s.bucket), url.PathEscape(name))
}

func (s *SupabaseStorage) setAuthHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+s.serviceKey)
	req.Header.Set("apikey", s.serviceKey)
}

func (s *SupabaseStorage) EnsureBucket(ctx context.Context) error {
	if !s.IsConfigured() {
		return nil
	}

	payload, _ := json.Marshal(map[string]any{
		"id":     s.bucket,
		"name":   s.bucket,
		"public": true,
	})

	endpoint := fmt.Sprintf("%s/storage/v1/bucket", s.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	s.setAuthHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ensure bucket request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusConflict {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	// Supabase returns 400 with "Duplicate" or "already exists" if the bucket already exists
	if resp.StatusCode == http.StatusBadRequest && (strings.Contains(strings.ToLower(string(body)), "already exists") || strings.Contains(strings.ToLower(string(body)), "duplicate")) {
		return nil
	}
	return fmt.Errorf("create bucket %q failed (%d): %s", s.bucket, resp.StatusCode, strings.TrimSpace(string(body)))
}

type supabaseListItem struct {
	Name      string `json:"name"`
	UpdatedAt string `json:"updated_at"`
	Metadata  *struct {
		Size     int64  `json:"size"`
		MimeType string `json:"mimetype"`
	} `json:"metadata"`
}

func (s *SupabaseStorage) ListFiles(ctx context.Context) ([]StorageFile, error) {
	if !s.IsConfigured() {
		return []StorageFile{}, nil
	}

	payload, _ := json.Marshal(map[string]any{
		"prefix": "",
		"limit":  200,
		"offset": 0,
		"sortBy": map[string]string{
			"column": "created_at",
			"order":  "desc",
		},
	})

	endpoint := fmt.Sprintf("%s/storage/v1/object/list/%s", s.baseURL, url.PathEscape(s.bucket))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	s.setAuthHeaders(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("list storage files: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("supabase list error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var rawItems []supabaseListItem
	if err := json.NewDecoder(resp.Body).Decode(&rawItems); err != nil {
		return nil, fmt.Errorf("decode storage list: %w", err)
	}

	files := make([]StorageFile, 0, len(rawItems))
	for _, item := range rawItems {
		if item.Name == "" || strings.HasPrefix(item.Name, ".") {
			continue
		}
		sf := StorageFile{
			Name:      item.Name,
			URL:       s.PublicURL(item.Name),
			UpdatedAt: item.UpdatedAt,
		}
		if item.Metadata != nil {
			sf.Size = item.Metadata.Size
			sf.MimeType = item.Metadata.MimeType
		}
		files = append(files, sf)
	}
	return files, nil
}

func sanitizeFilename(originalName string) string {
	base := filepath.Base(strings.TrimSpace(originalName))
	ext := strings.ToLower(filepath.Ext(base))
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	slug := models.Slugify(stem)
	if slug == "" {
		slug = "image"
	}
	if ext == "" {
		ext = ".jpg"
	}
	return fmt.Sprintf("%d-%s%s", time.Now().UnixMilli(), slug, ext)
}

func (s *SupabaseStorage) UploadFile(ctx context.Context, originalName, contentType string, data []byte) (*StorageFile, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("supabase storage is not configured")
	}

	fileName := sanitizeFilename(originalName)
	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, url.PathEscape(s.bucket), url.PathEscape(fileName))

	doUpload := func() (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		s.setAuthHeaders(req)
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("x-upsert", "true")
		return s.httpClient.Do(req)
	}

	resp, err := doUpload()
	if err != nil {
		return nil, fmt.Errorf("upload to supabase: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()

		// If the bucket was not created yet, try creating it once and retry the upload.
		if resp.StatusCode == http.StatusNotFound || strings.Contains(strings.ToLower(string(body)), "bucket not found") {
			if ensureErr := s.EnsureBucket(ctx); ensureErr == nil {
				retryResp, retryErr := doUpload()
				if retryErr == nil {
					defer retryResp.Body.Close()
					if retryResp.StatusCode == http.StatusOK || retryResp.StatusCode == http.StatusCreated {
						return &StorageFile{
							Name:      fileName,
							URL:       s.PublicURL(fileName),
							Size:      int64(len(data)),
							MimeType:  contentType,
							UpdatedAt: time.Now().UTC().Format(time.RFC3339),
						}, nil
					}
					retryBody, _ := io.ReadAll(io.LimitReader(retryResp.Body, 4096))
					return nil, fmt.Errorf("supabase upload error (%d): %s", retryResp.StatusCode, strings.TrimSpace(string(retryBody)))
				}
			}
		}

		return nil, fmt.Errorf("supabase upload error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	resp.Body.Close()

	return &StorageFile{
		Name:      fileName,
		URL:       s.PublicURL(fileName),
		Size:      int64(len(data)),
		MimeType:  contentType,
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *SupabaseStorage) DeleteFile(ctx context.Context, name string) error {
	if !s.IsConfigured() {
		return fmt.Errorf("supabase storage is not configured")
	}
	cleanName := filepath.Base(strings.TrimSpace(name))
	if cleanName == "" || cleanName == "." || cleanName == "/" {
		return fmt.Errorf("invalid file name")
	}

	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, url.PathEscape(s.bucket), url.PathEscape(cleanName))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	s.setAuthHeaders(req)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("delete from supabase: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("supabase delete error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}
