package file

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Mattcazz/Chat-TUI/pkg"
	"github.com/Mattcazz/Chat-TUI/server/resources/chat"
	"github.com/Mattcazz/Chat-TUI/server/utils"
	"github.com/go-chi/chi/v5"
)

// ---- Helpers ----

func injectChiParam(r *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func withUserID(r *http.Request, id int64) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), utils.CtxKeyUserID, id))
}

func newTestHandler(fileRepo FileRepository, msgPub chat.MessagePublisher) *Handler {
	svc := &Service{fileRepo: fileRepo, msgPublisher: msgPub}
	return NewHandler(svc)
}

// ---- fileInit ----

func TestHandler_FileInit_InvalidBody(t *testing.T) {
	h := newTestHandler(&mockFileRepo{}, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodPost, "/files/init", bytes.NewReader([]byte("not json")))
	req = withUserID(req, 1)
	w := httptest.NewRecorder()

	h.fileInit(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestHandler_FileInit_UploaderMismatch(t *testing.T) {
	h := newTestHandler(&mockFileRepo{}, &mockMessagePublisher{})

	body, _ := json.Marshal(pkg.InitFileUploadRequest{
		UploaderID:     2,
		FileName:       "test.txt",
		TotalSize:      100,
		TotalChunks:    1,
		ConversationID: 1,
	})
	req := httptest.NewRequest(http.MethodPost, "/files/init", bytes.NewReader(body))
	req = withUserID(req, 1)
	w := httptest.NewRecorder()

	h.fileInit(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusForbidden)
	}
}

// ---- uploadChunk ----

func TestHandler_UploadChunk_InvalidSessionID(t *testing.T) {
	h := newTestHandler(&mockFileRepo{}, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodPost, "/files/upload/abc/chunks", nil)
	req = injectChiParam(req, "session_id", "abc")
	w := httptest.NewRecorder()

	h.uploadChunk(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestHandler_UploadChunk_InvalidBody(t *testing.T) {
	h := newTestHandler(&mockFileRepo{}, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodPost, "/files/upload/1/chunks", bytes.NewReader([]byte("not json")))
	req = injectChiParam(req, "session_id", "1")
	w := httptest.NewRecorder()

	h.uploadChunk(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
}

// ---- assembleFile ----

func TestHandler_AssembleFile_InvalidSessionID(t *testing.T) {
	h := newTestHandler(&mockFileRepo{}, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodPost, "/files/upload/abc/assemble", nil)
	req = injectChiParam(req, "session_id", "abc")
	w := httptest.NewRecorder()

	h.assembleFile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
}

// ---- downloadFile ----

func TestHandler_DownloadFile_InvalidFileID(t *testing.T) {
	h := newTestHandler(&mockFileRepo{}, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodGet, "/files/download/abc", nil)
	req = injectChiParam(req, "file_id", "abc")
	w := httptest.NewRecorder()

	h.downloadFile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
}

func TestHandler_DownloadFile_ServiceError(t *testing.T) {
	repo := &mockFileRepo{
		getFileFn: func(_ context.Context, _ int64) (*File, error) {
			return nil, errors.New("not found")
		},
	}
	h := newTestHandler(repo, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodGet, "/files/download/1", nil)
	req = injectChiParam(req, "file_id", "1")
	req = withUserID(req, 1)
	w := httptest.NewRecorder()

	h.downloadFile(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestHandler_DownloadFile_OK(t *testing.T) {
	// Create a temp file to serve
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	content := []byte("hello file")
	if err := os.WriteFile(tmpFile, content, 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	repo := &mockFileRepo{
		getFileFn: func(_ context.Context, _ int64) (*File, error) {
			return &File{
				ID:          1,
				FileName:    "test.txt",
				Size:        int64(len(content)),
				StoragePath: tmpFile,
			}, nil
		},
	}
	h := newTestHandler(repo, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodGet, "/files/download/1", nil)
	req = injectChiParam(req, "file_id", "1")
	req = withUserID(req, 1)
	w := httptest.NewRecorder()

	h.downloadFile(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusOK)
	}

	wantDisp := "attachment; filename=test.txt"
	if got := w.Header().Get("Content-Disposition"); got != wantDisp {
		t.Errorf("Content-Disposition: got %q, want %q", got, wantDisp)
	}

	if got := w.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Errorf("Content-Type: got %q, want %q", got, "application/octet-stream")
	}

	if got := w.Header().Get("Content-Length"); got != strconv.Itoa(len(content)) {
		t.Errorf("Content-Length: got %q, want %q", got, strconv.Itoa(len(content)))
	}

	if got := w.Body.Bytes(); !bytes.Equal(got, content) {
		t.Errorf("body: got %q, want %q", got, content)
	}
}

// ---- cancelUpload ----

func TestHandler_CancelUpload_InvalidSessionID(t *testing.T) {
	h := newTestHandler(&mockFileRepo{}, &mockMessagePublisher{})

	req := httptest.NewRequest(http.MethodPost, "/files/upload/abc/cancel", nil)
	req = injectChiParam(req, "session_id", "abc")
	w := httptest.NewRecorder()

	h.cancelUpload(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status: got %d, want %d", w.Code, http.StatusBadRequest)
	}
}
