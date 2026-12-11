package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// FileStorage keeps artifact versions on the local filesystem.
type FileStorage struct {
	root        string
	maxFileSize int64
}

type StoredFile struct {
	Path     string
	Hash     string
	Size     int64
	MimeType string
}

func NewFileStorage(root string, maxFileSizeMB int64) (*FileStorage, error) {
	if root == "" || maxFileSizeMB <= 0 {
		return nil, fmt.Errorf("storage path and a positive file size limit are required")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absoluteRoot, 0700); err != nil {
		return nil, err
	}
	return &FileStorage{root: absoluteRoot, maxFileSize: maxFileSizeMB << 20}, nil
}

func (s *FileStorage) artifactPath(artifactID string) (string, error) {
	if artifactID == "" || artifactID == "." || artifactID == ".." || strings.ContainsAny(artifactID, `/\`) {
		return "", fmt.Errorf("invalid artifact ID")
	}
	return filepath.Join(s.root, artifactID), nil
}

func (s *FileStorage) SaveFile(header *multipart.FileHeader, artifactID string, version int) (*StoredFile, error) {
	if header == nil || version < 1 {
		return nil, fmt.Errorf("a file and positive version are required")
	}
	if header.Size > s.maxFileSize {
		return nil, fmt.Errorf("file exceeds the %d byte limit", s.maxFileSize)
	}
	artifactPath, err := s.artifactPath(artifactID)
	if err != nil {
		return nil, err
	}
	source, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer source.Close()
	directory := filepath.Join(artifactPath, fmt.Sprintf("v%d", version))
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	// Unique paths keep concurrent amendment proposals from replacing each other.
	destination, err := os.CreateTemp(directory, "upload-*")
	if err != nil {
		return nil, err
	}
	complete := false
	defer func() {
		destination.Close()
		if !complete {
			os.Remove(destination.Name())
		}
	}()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(destination, hash), io.LimitReader(source, s.maxFileSize+1))
	if err != nil {
		return nil, err
	}
	if size > s.maxFileSize {
		return nil, fmt.Errorf("file exceeds the %d byte limit", s.maxFileSize)
	}
	if err := destination.Close(); err != nil {
		return nil, err
	}
	file, err := os.Open(destination.Name())
	if err != nil {
		return nil, err
	}
	sniff := make([]byte, 512)
	n, readErr := file.Read(sniff)
	file.Close()
	if readErr != nil && readErr != io.EOF {
		return nil, readErr
	}
	complete = true
	return &StoredFile{Path: destination.Name(), Hash: hex.EncodeToString(hash.Sum(nil)), Size: size, MimeType: http.DetectContentType(sniff[:n])}, nil
}

func (s *FileStorage) checkPath(path string) error {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	relative, err := filepath.Rel(s.root, absolutePath)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return fmt.Errorf("file path must be inside the storage directory")
	}
	return nil
}

func (s *FileStorage) CalculateFileHash(path string) (string, error) {
	if err := s.checkPath(path); err != nil {
		return "", err
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func (s *FileStorage) DeleteFile(path string) error {
	if err := s.checkPath(path); err != nil {
		return err
	}
	return os.Remove(path)
}

func (s *FileStorage) DeleteArtifactFiles(artifactID string) error {
	path, err := s.artifactPath(artifactID)
	if err != nil {
		return err
	}
	return os.RemoveAll(path)
}
