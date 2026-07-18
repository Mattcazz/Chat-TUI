package file

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Mattcazz/Chat-TUI/pkg"
	"github.com/Mattcazz/Chat-TUI/server/resources/chat"
)

// newTestService builds a Service with no TxManager.
// Tests that require transactions (InitFileUpload, FinalizeFileUpload, CancelUploadSession)
// are left for integration tests.
func newTestService(fileRepo FileRepository, msgPub chat.MessagePublisher) *Service {
	return &Service{fileRepo: fileRepo, msgPublisher: msgPub}
}

// ---- GetFile ----

func TestService_GetFile_OK(t *testing.T) {
	repo := &mockFileRepo{
		getFileFn: func(_ context.Context, id int64) (*File, error) {
			return &File{ID: id, FileName: "test.txt"}, nil
		},
	}
	svc := newTestService(repo, &mockMessagePublisher{})

	file, err := svc.GetFile(context.Background(), 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if file.ID != 1 {
		t.Errorf("got ID %d, want 1", file.ID)
	}
	if file.FileName != "test.txt" {
		t.Errorf("got filename %q, want %q", file.FileName, "test.txt")
	}
}

func TestService_GetFile_Error(t *testing.T) {
	repo := &mockFileRepo{
		getFileFn: func(_ context.Context, _ int64) (*File, error) {
			return nil, errors.New("db error")
		},
	}
	svc := newTestService(repo, &mockMessagePublisher{})

	_, err := svc.GetFile(context.Background(), 1, 1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---- UploadFileChunk ----

func TestService_UploadFileChunk_OK(t *testing.T) {
	// Create temp upload directory expected by the service.
	sessionDir := filepath.Join(string(TmpUploadsPath), "session-1")
	if err := os.MkdirAll(sessionDir, os.ModePerm); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(string(TmpUploadsPath)) })

	repo := &mockFileRepo{}
	svc := newTestService(repo, &mockMessagePublisher{})

	req := &pkg.UploadFileChunkRequest{
		ChunkIndex: 0,
		ChunkData:  []byte("chunk data"),
		Size:       10,
		Checksum:   "abc",
	}

	err := svc.UploadFileChunk(context.Background(), 1, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify chunk file was written.
	chunkPath := filepath.Join(string(TmpUploadsPath), "session-1/chunk-0.bin")
	if _, err := os.Stat(chunkPath); os.IsNotExist(err) {
		t.Errorf("expected chunk file to exist at %s", chunkPath)
	}
}

func TestService_UploadFileChunk_WriteSizeMismatch(t *testing.T) {
	sessionDir := filepath.Join(string(TmpUploadsPath), "session-1")
	if err := os.MkdirAll(sessionDir, os.ModePerm); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(string(TmpUploadsPath)) })

	repo := &mockFileRepo{}
	svc := newTestService(repo, &mockMessagePublisher{})

	req := &pkg.UploadFileChunkRequest{
		ChunkIndex: 0,
		ChunkData:  []byte("short"),
		Size:       100, // mismatched size
		Checksum:   "abc",
	}

	err := svc.UploadFileChunk(context.Background(), 1, req)
	if err == nil {
		t.Fatal("expected error for size mismatch, got nil")
	}
}

func TestService_UploadFileChunk_InsertChunkError(t *testing.T) {
	sessionDir := filepath.Join(string(TmpUploadsPath), "session-1")
	if err := os.MkdirAll(sessionDir, os.ModePerm); err != nil {
		t.Fatalf("failed to create session dir: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(string(TmpUploadsPath)) })

	repo := &mockFileRepo{
		insertFileChunkFn: func(_ context.Context, _ *FileChunk) error {
			return errors.New("insert failed")
		},
	}
	svc := newTestService(repo, &mockMessagePublisher{})

	req := &pkg.UploadFileChunkRequest{
		ChunkIndex: 0,
		ChunkData:  []byte("chunk data"),
		Size:       10,
		Checksum:   "abc",
	}

	err := svc.UploadFileChunk(context.Background(), 1, req)
	if err == nil {
		t.Fatal("expected error from repo, got nil")
	}

	// Verify chunk file was cleaned up on error.
	chunkPath := filepath.Join(string(TmpUploadsPath), "session-1/chunk-0.bin")
	if _, err := os.Stat(chunkPath); !os.IsNotExist(err) {
		t.Errorf("expected chunk file to be cleaned up at %s", chunkPath)
	}
}
