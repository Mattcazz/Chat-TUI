package file

import (
	"context"
	"database/sql"

	"github.com/Mattcazz/Chat-TUI/pkg"
)

// ---- Mock FileRepository ----

type mockFileRepo struct {
	getFileFn                           func(ctx context.Context, fileID int64) (*File, error)
	createFileFn                        func(ctx context.Context, file *File) error
	deleteFileFn                        func(ctx context.Context, fileID int64) error
	getUploadSessionFn                  func(ctx context.Context, sessionID int64) (*UploadSession, error)
	initUploadSessionFn                 func(ctx context.Context, uploadSession *UploadSession) error
	deleteUploadSessionFn               func(ctx context.Context, sessionID int64) error
	insertFileChunkFn                   func(ctx context.Context, fileChunk *FileChunk) error
	deleteFileChunksFromUploadSessionFn func(ctx context.Context, sessionID int64) error
	getChunksCountForSessionFn          func(ctx context.Context, sessionID int64) (int64, error)
	updateFileStatusAndPathFn           func(ctx context.Context, fileID int64, status FileStatus, finalPath string) error
	updateUploadSessionStatusFn         func(ctx context.Context, sessionID int64, status UploadSessionStatus) error
}

func (m *mockFileRepo) WithTx(_ *sql.Tx) *FileStore { return nil }

func (m *mockFileRepo) GetFile(ctx context.Context, fileID int64) (*File, error) {
	if m.getFileFn != nil {
		return m.getFileFn(ctx, fileID)
	}
	return &File{ID: fileID}, nil
}

func (m *mockFileRepo) CreateFile(ctx context.Context, file *File) error {
	if m.createFileFn != nil {
		return m.createFileFn(ctx, file)
	}
	file.ID = 1
	return nil
}

func (m *mockFileRepo) DeleteFile(ctx context.Context, fileID int64) error {
	if m.deleteFileFn != nil {
		return m.deleteFileFn(ctx, fileID)
	}
	return nil
}

func (m *mockFileRepo) GetUploadSession(ctx context.Context, sessionID int64) (*UploadSession, error) {
	if m.getUploadSessionFn != nil {
		return m.getUploadSessionFn(ctx, sessionID)
	}
	return &UploadSession{ID: sessionID}, nil
}

func (m *mockFileRepo) InitUploadSession(ctx context.Context, uploadSession *UploadSession) error {
	if m.initUploadSessionFn != nil {
		return m.initUploadSessionFn(ctx, uploadSession)
	}
	uploadSession.ID = 1
	return nil
}

func (m *mockFileRepo) DeleteUploadSession(ctx context.Context, sessionID int64) error {
	if m.deleteUploadSessionFn != nil {
		return m.deleteUploadSessionFn(ctx, sessionID)
	}
	return nil
}

func (m *mockFileRepo) InsertFileChunk(ctx context.Context, fileChunk *FileChunk) error {
	if m.insertFileChunkFn != nil {
		return m.insertFileChunkFn(ctx, fileChunk)
	}
	fileChunk.ID = 1
	return nil
}

func (m *mockFileRepo) DeleteFileChunksFromUploadSession(ctx context.Context, sessionID int64) error {
	if m.deleteFileChunksFromUploadSessionFn != nil {
		return m.deleteFileChunksFromUploadSessionFn(ctx, sessionID)
	}
	return nil
}

func (m *mockFileRepo) GetChunksCountForSession(ctx context.Context, sessionID int64) (int64, error) {
	if m.getChunksCountForSessionFn != nil {
		return m.getChunksCountForSessionFn(ctx, sessionID)
	}
	return 0, nil
}

func (m *mockFileRepo) UpdateFileStatusAndPath(ctx context.Context, fileID int64, status FileStatus, finalPath string) error {
	if m.updateFileStatusAndPathFn != nil {
		return m.updateFileStatusAndPathFn(ctx, fileID, status, finalPath)
	}
	return nil
}

func (m *mockFileRepo) UpdateUploadSessionStatus(ctx context.Context, sessionID int64, status UploadSessionStatus) error {
	if m.updateUploadSessionStatusFn != nil {
		return m.updateUploadSessionStatusFn(ctx, sessionID, status)
	}
	return nil
}

// ---- Mock Message Publisher ----

type mockMessagePublisher struct {
	checkConversationFn         func(ctx context.Context, convID int64, userID int64) error
	createAndPublishMessageTxFn func(ctx context.Context, tx *sql.Tx, senderID, convID int64, content string, msgType pkg.MsgType) error
}

func (m *mockMessagePublisher) CheckConversation(ctx context.Context, convID int64, userID int64) error {
	if m.checkConversationFn != nil {
		return m.checkConversationFn(ctx, convID, userID)
	}
	return nil
}

func (m *mockMessagePublisher) CreateAndPublishMessageTx(ctx context.Context, tx *sql.Tx, senderID, convID int64, content string, msgType pkg.MsgType) error {
	if m.createAndPublishMessageTxFn != nil {
		return m.createAndPublishMessageTxFn(ctx, tx, senderID, convID, content, msgType)
	}
	return nil
}
