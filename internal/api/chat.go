package api

import (
	"net/http"

	"devsconnect/internal/store"
)

func (a *API) getChatRooms(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := jsParseInt(r.URL.Query().Get("userId"))
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "Error while getting chats , server error",
			errText("NaN is not a valid Int value")))
		return
	}
	rooms, err := a.store.ChatRoomsForUser(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error while getting chats , server error", err))
		return
	}
	out := make([]chatRoomJSON, 0, len(rooms))
	for _, room := range rooms {
		members := make([]chatMemberJSON, 0, len(room.Members))
		for _, m := range room.Members {
			members = append(members, chatMemberJSON{
				ID:         m.ID,
				UserID:     m.UserID,
				ChatRoomID: m.ChatRoomID,
				JoinedAt:   jsTime(m.JoinedAt),
				User: chatUserJSON{
					ID:          m.UserID,
					Name:        m.UserName,
					CollegeName: m.UserCollege,
				},
			})
		}
		out = append(out, chatRoomJSON{
			ID:        room.ID,
			PostID:    room.PostID,
			CreatedAt: jsTime(room.CreatedAt),
			Post: chatRoomPostJSON{
				ID:              room.PostID,
				Name:            room.PostName,
				ThumbnailImgURL: room.PostThumbnail,
			},
			Members: members,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "Success", "data": out})
}

type sendMessageRequest struct {
	ChatRoomID any    `json:"chatRoomId"`
	SenderID   any    `json:"senderId"`
	Content    string `json:"content"`
}

func (a *API) sendMessage(w http.ResponseWriter, r *http.Request) {
	var body sendMessageRequest
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error in sedning message , server Error", err))
		return
	}
	chatRoomID, ok1 := jsToInt(body.ChatRoomID)
	senderID, ok2 := jsToInt(body.SenderID)
	if !ok1 || !ok2 {
		writeJSON(w, http.StatusOK, apiError(500, "Error in sedning message , server Error",
			errText("NaN is not a valid Int value")))
		return
	}
	msg, err := a.store.CreateMessage(r.Context(), chatRoomID, senderID, body.Content)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Error in sedning message , server Error", err))
		return
	}
	// "Sucess" is the original response text.
	writeJSON(w, http.StatusOK, map[string]any{
		"status": 200, "message": "Sucess", "data": messageToJSON(*msg),
	})
}

func messageToJSON(m store.Message) messageJSON {
	return messageJSON{
		ID:         m.ID,
		ChatRoomID: m.ChatRoomID,
		SenderID:   m.SenderID,
		Content:    m.Content,
		SentAt:     jsTime(m.SentAt),
	}
}

func (a *API) getMessages(w http.ResponseWriter, r *http.Request) {
	chatRoomID, ok := jsParseInt(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusOK, apiError(200, "Error in getting messages , internal server error",
			errText("NaN is not a valid Int value")))
		return
	}
	messages, err := a.store.MessagesForRoom(r.Context(), chatRoomID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(200, "Error in getting messages , internal server error", err))
		return
	}
	out := make([]messageWithSenderJSON, 0, len(messages))
	for _, m := range messages {
		out = append(out, messageWithSenderJSON{
			messageJSON: messageToJSON(m),
			Sender: chatUserJSON{
				ID:          m.SenderID,
				Name:        m.SenderName,
				CollegeName: m.SenderCollege,
			},
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "messages": out})
}
