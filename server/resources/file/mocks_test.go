package file

import (
	"context"
	"database/sql"

	"github.com/Mattcazz/Chat-TUI/pkg"
	"github.com/Mattcazz/Chat-TUI/server/resources/chat"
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

// ---- Mock Chat Repository ----

type mockChatRepo struct {
	getConversationFn func(ctx context.Context, id, limit int64) (*pkg.ConversationResponse, error)
	createMessageFn   func(ctx context.Context, msg *chat.Message) (*pkg.MsgResponse, error)
}

func (m *mockChatRepo) WithTx(_ *sql.Tx) *chat.ConversationStore { return nil }

func (m *mockChatRepo) GetConversation(ctx context.Context, id, limit int64) (*pkg.ConversationResponse, error) {
	if m.getConversationFn != nil {
		return m.getConversationFn(ctx, id, limit)
	}
	return &pkg.ConversationResponse{ID: id}, nil
}

func (m *mockChatRepo) CreateMessage(ctx context.Context, msg *chat.Message) (*pkg.MsgResponse, error) {
	if m.createMessageFn != nil {
		return m.createMessageFn(ctx, msg)
	}
	return &pkg.MsgResponse{}, nil
}

func (m *mockChatRepo) AddParticipantToConversation(ctx context.Context, conversationID, participantID int64, role chat.ParticipantRole) error {
	return nil
}

func (m *mockChatRepo) CreateConversation(ctx context.Context, c *chat.Conversation) error {
	return nil
}

func (m *mockChatRepo) DeleteConversation(ctx context.Context, id int64) error {
	return nil
}

func (m *mockChatRepo) EditConversation(ctx context.Context, c *chat.Conversation) error {
	return nil
}

func (m *mockChatRepo) DeleteMessage(ctx context.Context, id int64) error {
	return nil
}

func (m *mockChatRepo) GetMessage(ctx context.Context, id int64) (*chat.Message, error) {
	return nil, nil
}

func (m *mockChatRepo) GetConversationDM(ctx context.Context, firstID, secondID, limit int64) (*pkg.ConversationResponse, error) {
	return &pkg.ConversationResponse{}, nil
}
