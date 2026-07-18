package chat

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/Mattcazz/Chat-TUI/pkg"
	"github.com/Mattcazz/Chat-TUI/server/resources/middleware"
	"github.com/Mattcazz/Chat-TUI/server/utils"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	convService *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{
		convService: s,
	}
}

func (h *Handler) RegisterRoutes(r *chi.Mux) {
	r.Route("/conversations", func(r chi.Router) {
		r.Post("/", middleware.JWTAuth(h.postConversationDM))
		r.Get("/{conversation_id}", middleware.JWTAuth(h.getConversation))
		r.Delete("/{conversation_id}", middleware.JWTAuth(h.deleteConversation))
		r.Post("/{conversation_id}/message", middleware.JWTAuth(h.postMessageInConversation))
		r.Get("/{conversation_id}/stream", middleware.JWTAuth(h.streamConversationMessages))
	})
}

func (h *Handler) getConversation(w http.ResponseWriter, r *http.Request) {
	conversationIDStr := chi.URLParam(r, "conversation_id")
	log.Printf("Handler.getConversation: Retrieving conversation with ID %s", conversationIDStr)

	userID := r.Context().Value(utils.CtxKeyUserID)
	conversationID, err := strconv.Atoi(conversationIDStr)
	if err != nil {
		log.Printf("Handler.getConversation: Invalid conversation ID format: %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	conversation, err := h.convService.GetConversation(r.Context(), int64(conversationID), userID.(int64))
	if err != nil {
		log.Printf("Handler.getConversation: Failed to get conversation ID %d: %v", conversationID, err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	log.Printf("Handler.getConversation: Successfully retrieved conversation ID %d", conversationID)
	utils.WriteJSON(w, http.StatusOK, conversation)
}

func (h *Handler) postConversationDM(w http.ResponseWriter, r *http.Request) {
	senderID := r.Context().Value(utils.CtxKeyUserID)
	log.Printf("Handler.postConversationDM: User ID %d requesting to create or get DM conversation", senderID)

	var createConvReq pkg.CreateConversationDmRequest

	if err := json.NewDecoder(r.Body).Decode(&createConvReq); err != nil {
		log.Printf("Handler.postConversationDM: Failed to decode request body: %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	log.Printf("Handler.postConversationDM: Getting or creating DM with participant ID %d", createConvReq.ParticipantID)
	conversation, err := h.convService.GetOrCreateDM(r.Context(), senderID.(int64), createConvReq.ParticipantID)
	if err != nil {
		log.Printf("Handler.postConversationDM: Failed to get or create DM conversation: %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	log.Printf("Handler.postConversationDM: Successfully retrieved or created conversation ID %d", conversation.ID)
	utils.WriteJSON(w, http.StatusAccepted, conversation)
}

func (h *Handler) deleteConversation(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) postMessageInConversation(w http.ResponseWriter, r *http.Request) {
	senderID := r.Context().Value(utils.CtxKeyUserID)
	log.Printf("Handler.postMessageInConversation: User ID %d posting message", senderID)

	var msgReq pkg.SendMsgRequest

	if err := json.NewDecoder(r.Body).Decode(&msgReq); err != nil {
		log.Printf("Handler.postMessageInConversation: Failed to decode request body: %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	conversationIDStr := chi.URLParam(r, "conversation_id")
	log.Printf("Handler.postMessageInConversation: Posting to conversation ID %s", conversationIDStr)

	conversationID, err := strconv.Atoi(conversationIDStr)
	if err != nil {
		log.Printf("Handler.postMessageInConversation: Invalid conversation ID format: %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	// this is the endpoint to post text messages, so the type is always MsgTypeText
	// file resource will have a different endpoint and will specify the type in the request body
	if err := h.convService.PostConversationMsg(r.Context(), senderID.(int64), int64(conversationID), msgReq.Content, pkg.MsgTypeText); err != nil {
		log.Printf("Handler.postMessageInConversation: Failed to post message to conversation ID %d: %v", conversationID, err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	log.Printf("Handler.postMessageInConversation: Successfully posted message to conversation ID %d", conversationID)
	utils.WriteJsonMsg(w, http.StatusAccepted, "Msg sent")
}

func (h *Handler) streamConversationMessages(w http.ResponseWriter, r *http.Request) {
	conversationIDStr := chi.URLParam(r, "conversation_id")
	log.Printf("Handler.streamConversationMessages: Starting message stream for conversation ID %s", conversationIDStr)

	senderID := r.Context().Value(utils.CtxKeyUserID)

	conversationID, err := strconv.Atoi(conversationIDStr)
	if err != nil {
		log.Printf("Handler.streamConversationMessages: Invalid conversation ID format: %v", err)
		utils.WriteJSONError(w, http.StatusBadRequest, err)
		return
	}

	flusher, ok := w.(http.Flusher) // if the ResponseWriter supports flushing (which is required for streaming)
	if !ok {
		log.Printf("Handler.streamConversationMessages: Streaming not supported by response writer for conversation ID %d", conversationID)
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch, err := h.convService.SubscribeToConversation(r.Context(), int64(conversationID), senderID.(int64))
	if err != nil {
		log.Printf("Handler.streamConversationMessages: Failed to subscribe to conversation ID %d: %v", conversationID, err)
		utils.WriteJSONError(w, http.StatusInternalServerError, err)
		return
	}
	log.Printf("Handler.streamConversationMessages: Client subscribed to conversation ID %d", conversationID)
	defer h.convService.UnsubscribeFromConversation(int64(conversationID), senderID.(int64), ch)

	for {
		select {
		case msg := <-ch:
			utils.WriteJSON(w, http.StatusOK, msg)
			flusher.Flush() // send whatever is in the buffer to the client immediately
		case <-r.Context().Done():
			log.Printf("Handler.streamConversationMessages: Client disconnected from conversation ID %d", conversationID)
			return // client disconnected
		}
	}
}
