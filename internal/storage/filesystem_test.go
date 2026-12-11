package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func upload(t *testing.T, contents []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "example.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", "/", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(2 << 20); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { request.MultipartForm.RemoveAll() })
	return request.MultipartForm.File["file"][0]
}

func TestFileStorageRoundTripAndIndependentProposals(t *testing.T) {
	s, err := NewFileStorage(t.TempDir(), 1)
	if err != nil {
		t.Fatal(err)
	}
	contents := []byte("artifact version one\n")
	first, err := s.SaveFile(upload(t, contents), "artifact-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	expected := sha256.Sum256(contents)
	if first.Hash != hex.EncodeToString(expected[:]) || first.Size != int64(len(contents)) || first.MimeType != "text/plain; charset=utf-8" {
		t.Fatalf("unexpected stored metadata: %+v", first)
	}
	second, err := s.SaveFile(upload(t, []byte("another proposal")), "artifact-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if first.Path == second.Path {
		t.Fatal("a proposal overwrote an existing file")
	}
	actual, err := os.ReadFile(first.Path)
	if err != nil || !bytes.Equal(actual, contents) {
		t.Fatalf("original changed: %q, %v", actual, err)
	}
	hash, err := s.CalculateFileHash(first.Path)
	if err != nil || hash != first.Hash {
		t.Fatalf("hash mismatch: %s, %v", hash, err)
	}
	if err := s.DeleteFile(second.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(second.Path); !os.IsNotExist(err) {
		t.Fatal("proposal was not deleted")
	}
	if err := s.DeleteArtifactFiles("artifact-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(first.Path); !os.IsNotExist(err) {
		t.Fatal("artifact files were not deleted")
	}
}

func TestFileStorageRejectsOversizeAndEscapingPaths(t *testing.T) {
	root := t.TempDir()
	s, err := NewFileStorage(root, 1)
	if err != nil {
		t.Fatal(err)
	}
	header := upload(t, bytes.Repeat([]byte("x"), (1<<20)+1))
	if _, err := s.SaveFile(header, "large", 1); err == nil {
		t.Fatal("oversize file was accepted")
	}
	header.Size = 1 // Enforce the limit on bytes copied, too.
	if _, err := s.SaveFile(header, "large", 1); err == nil {
		t.Fatal("forged size bypassed limit")
	}
	files, err := os.ReadDir(filepath.Join(root, "large", "v1"))
	if err != nil || len(files) != 0 {
		t.Fatalf("partial upload remains: %v, %v", files, err)
	}
	for _, id := range []string{"", ".", "..", "../outside", `..\outside`} {
		if _, err := s.SaveFile(upload(t, []byte("test")), id, 1); err == nil {
			t.Fatalf("accepted ID %q", id)
		}
		if err := s.DeleteArtifactFiles(id); err == nil {
			t.Fatalf("accepted deletion of ID %q", id)
		}
	}
	outside := filepath.Join(filepath.Dir(root), "outside")
	if err := s.DeleteFile(outside); err == nil {
		t.Fatal("accepted deletion outside storage")
	}
	if _, err := s.CalculateFileHash(outside); err == nil {
		t.Fatal("accepted hashing outside storage")
	}
}
