package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "image/jpeg"
	_ "image/png"

	"github.com/rangodisco/yhar/api/models"
	"github.com/rangodisco/yhar/api/repositories"
	_ "golang.org/x/image/webp"

	"golang.org/x/image/draw"
)

type FileConfig struct {
	MaxSize           int64
	AllowedTypes      []string
	AllowedExtensions []string
}

var DefaultConfig = FileConfig{
	MaxSize:           5 << 20,
	AllowedTypes:      []string{"image/jpeg", "image/png", "image/gif", "image/webp"},
	AllowedExtensions: []string{".jpg", ".jpeg", ".png", ".gif", ".webp"},
}

var httpClient = &http.Client{Timeout: 15 * time.Second}

type ImageService struct {
	repo *repositories.ImageRepository
}

func NewImageService(repo *repositories.ImageRepository) *ImageService {
	return &ImageService{repo: repo}
}

// GetOrCreate looks for the url in database, if it doesn't exist, creates, persists and returns the image
func (s *ImageService) GetOrCreate(ctx context.Context, url string) (*models.Image, error) {
	if url == "" {
		return nil, fmt.Errorf("url is empty")
	}

	filename, err := s.SaveDistant(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("unable to save image locally: %w", err)
	}

	return s.Persist(ctx, filename)
}

func (s *ImageService) Persist(ctx context.Context, filename string) (*models.Image, error) {
	model := &models.Image{
		Path: filename,
		Type: "distant",
	}

	err := s.repo.Persist(ctx, model)
	if err != nil {
		return nil, err
	}
	return model, nil
}

// Validate ensure that the given file respect our requirements
func (s *ImageService) Validate(file *multipart.FileHeader, buf []byte) error {
	ext := strings.ToLower(filepath.Ext(file.Filename))

	if !slices.Contains(DefaultConfig.AllowedExtensions, ext) {
		return fmt.Errorf("extension is not valid got: %s", ext)
	}

	contentType := http.DetectContentType(buf)

	if !slices.Contains(DefaultConfig.AllowedTypes, contentType) {
		return fmt.Errorf("type is not allowed, got: %s", contentType)
	}

	return nil
}

func (s *ImageService) SaveDistant(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("unable to build req: %w", err)
	}

	res, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("unable to fetch img")
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Printf("unable to close body: %v", err)
		}
	}(res.Body)

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unable to fetch img: server returned %s", res.Status)
	}

	data, err := io.ReadAll(io.LimitReader(res.Body, DefaultConfig.MaxSize+1))
	if err != nil {
		return "", fmt.Errorf("unable to read image: %w", err)
	}

	if int64(len(data)) > DefaultConfig.MaxSize {
		return "", fmt.Errorf("image is larger than %d bytes", DefaultConfig.MaxSize)
	}

	return s.SaveLocally(ctx, data)
}

// SaveLocally saves a distant image to our local images dir
func (s *ImageService) SaveLocally(ctx context.Context, data []byte) (string, error) {
	// Probably overkill, just needed a random string
	rawHash := sha256.Sum256(data)
	hash := hex.EncodeToString(rawHash[:])[:16]
	filename := fmt.Sprintf("%s.%s", hash, "jpg")
	err := os.MkdirAll("images", 0755)
	if err != nil {
		return "", fmt.Errorf("unable to create dir: %w", err)
	}

	path := fmt.Sprintf("images/%s", filename)

	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("unable to create file: %w", err)
	}

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Printf("unable to close file: %v", err)
		}
	}(file)

	// Resize & encode img to jpg
	img, err := s.resizeImg(data)
	if err != nil {
		return "", fmt.Errorf("unable to resize img: %w", err)
	}

	err = jpeg.Encode(file, img, nil)
	if err != nil {
		return "", fmt.Errorf("unable to write file: %w", err)
	}

	return filename, nil
}

// resizeImg resizes img to 500/500 (which is later encoded in jpeg)
func (s *ImageService) resizeImg(data []byte) (*image.RGBA, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unable to decode data into image: %w", err)
	}

	dst := image.NewRGBA(image.Rect(0, 0, 500, 500))
	draw.NearestNeighbor.Scale(dst, dst.Rect, img, img.Bounds(), draw.Over, nil)

	return dst, nil
}
