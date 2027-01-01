package services

import (
	"archive/zip"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type ImportService struct {
}

func NewImportService() *ImportService {
	return &ImportService{}
}

func (s *ImportService) SaveListensFiles(zipFile *zip.Reader, directory string) error {
	err := os.MkdirAll(directory, 0755)
	if err != nil {
		return err
	}

	for _, entry := range zipFile.File {
		isValid, _ := path.Match("listens/*/*.jsonl", entry.Name)
		if !isValid {
			continue
		}

		src, err := entry.Open()
		if err != nil {
			return err
		}

		name := strings.ReplaceAll(strings.TrimPrefix(entry.Name, "listens/"), "/", "-")
		dst, err := os.Create(filepath.Join(directory, name))
		if err != nil {
			src.Close()
			return err
		}

		_, err = io.Copy(dst, src)
		src.Close()
		dst.Close()
		if err != nil {
			return err
		}
	}

	return nil
}
