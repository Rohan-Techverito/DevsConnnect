package api

import (
	"errors"
	"net/http"

	"devsconnect/internal/store"
)

type createContributionRequest struct {
	RequesterID         any    `json:"requesterId"`
	PostID              any    `json:"postId"`
	Status              string `json:"status"`
	InterestDescription string `json:"interestDescription"`
	WishesToWorkOn      string `json:"wishesToWorkOn"`
}

func (a *API) createContributionRequest(w http.ResponseWriter, r *http.Request) {
	var body createContributionRequest
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server Error", err))
		return
	}
	requesterID, ok1 := jsToInt(body.RequesterID)
	postID, ok2 := jsToInt(body.PostID)
	if !ok1 || !ok2 {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server Error",
			errText("NaN is not a valid Int value")))
		return
	}
	created, err := a.store.CreateContribution(r.Context(), store.NewContribution{
		RequesterID:         requesterID,
		PostID:              postID,
		Status:              body.Status,
		InterestDescription: body.InterestDescription,
		WishesToWorkOn:      body.WishesToWorkOn,
	})
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server Error", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": 200, "data": contributionToJSON(*created), "message": "success",
	})
}

type updateContributionStatusRequest struct {
	ID          any    `json:"id"`
	RequesterID any    `json:"requesterId"`
	PostID      any    `json:"postId"`
	Status      string `json:"status"`
}

func (a *API) updateContributionStatus(w http.ResponseWriter, r *http.Request) {
	var body updateContributionStatusRequest
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server error", err))
		return
	}
	id, ok1 := jsToInt(body.ID)
	requesterID, ok2 := jsToInt(body.RequesterID)
	postID, ok3 := jsToInt(body.PostID)
	if !ok1 || !ok2 || !ok3 {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server error",
			errText("NaN is not a valid Int value")))
		return
	}
	ctx := r.Context()

	existing, err := a.store.FindContribution(ctx, id, requesterID, postID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server error", err))
		return
	}
	if existing == nil {
		writeJSON(w, http.StatusOK, apiMessage(401, "Request not found for the post"))
		return
	}

	updated, err := a.store.UpdateContributionStatus(ctx, id, requesterID, postID, body.Status)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server error", err))
		return
	}

	chatRoomUserStatus := 500
	if body.Status == "Accepted" {
		roomID, err := a.store.FindChatRoomByPostID(ctx, postID)
		if err != nil {
			writeJSON(w, http.StatusOK, apiError(500, "Internal server error", err))
			return
		}
		if err := a.store.CreateChatRoomMember(ctx, requesterID, roomID); err != nil {
			writeJSON(w, http.StatusOK, apiError(500, "Internal server error", err))
			return
		}
		chatRoomUserStatus = 200
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":             200,
		"message":            "success",
		"data":               contributionToJSON(*updated),
		"chatRoomUserStatus": chatRoomUserStatus,
	})
}

func (a *API) getContributionRequests(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := jsParseInt(r.URL.Query().Get("userId"))
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server Error",
			errText("NaN is not a valid Int value")))
		return
	}
	user, err := a.store.FindUserByID(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server Error", err))
		return
	}
	if user == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "User not found"})
		return
	}
	requests, err := a.store.ListReceivedContributions(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal server Error", err))
		return
	}
	out := make([]receivedContributionJSON, 0, len(requests))
	for _, c := range requests {
		out = append(out, receivedToJSON(c))
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": 200, "message": "success", "data": out})
}

func (a *API) getMyContributionRequests(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID, ok := jsParseInt(r.URL.Query().Get("userId"))
	if !ok {
		writeJSON(w, http.StatusOK, apiError(500, "Internal Server Error",
			errText("NaN is not a valid Int value")))
		return
	}
	requests, err := a.store.ListMyContributions(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "Internal Server Error", err))
		return
	}
	out := make([]myRequestJSON, 0, len(requests))
	for _, c := range requests {
		out = append(out, myRequestJSON{
			ID:                  c.ID,
			Status:              c.Status,
			InterestDescription: c.InterestDescription,
			WishesToWorkOn:      c.WishesToWorkOn,
			CreatedAt:           jsTime(c.CreatedAt),
			Post: myRequestPostJSON{
				ID:          c.PostID,
				Name:        c.PostName,
				Description: c.PostDescription,
				User:        c.PostUserName,
			},
		})
	}
	// The original answers with status 500 in the body even on success.
	writeJSON(w, http.StatusOK, map[string]any{"status": 500, "message": "success", "data": out})
}

type updateRatingRequest struct {
	ReqID any `json:"reqId"`
	Value any `json:"value"`
}

func (a *API) updateContributionRating(w http.ResponseWriter, r *http.Request) {
	var body updateRatingRequest
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusOK, apiError(200, "Internal server error cannot update rating", err))
		return
	}
	id, ok1 := jsToInt(body.ReqID)
	value, ok2 := jsToInt(body.Value)
	if !ok1 || !ok2 {
		writeJSON(w, http.StatusOK, apiError(200, "Internal server error cannot update rating",
			errText("NaN is not a valid Int value")))
		return
	}
	err := a.store.UpdateContributionRating(r.Context(), id, value)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, apiError(200, "Internal server error cannot update rating",
			errText("\nInvalid `prisma.contributionRequests.update()` invocation:\n\n\nAn operation failed because it depends on one or more records that were required but not found. Record to update not found.")))
		return
	}
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(200, "Internal server error cannot update rating", err))
		return
	}
	writeJSON(w, http.StatusOK, apiMessage(200, "success"))
}
