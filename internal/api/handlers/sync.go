package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"finsense-api/internal/api/middleware"
	"finsense-api/internal/models"
	"finsense-api/internal/services"
	"finsense-api/internal/utils"
)

type SyncHandler struct {
	syncService *services.SyncService
}

func NewSyncHandler(syncService *services.SyncService) *SyncHandler {
	return &SyncHandler{syncService: syncService}
}

func (h *SyncHandler) PushPull(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.RespondWithError(w, http.StatusUnauthorized, utils.ErrAuthUnauthorized, "Usuário não autenticado.", nil)
		return
	}

	var req models.PushPullRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[SYNC ERROR] PushPull invalid payload user=%s err=%v", userID, err)
		utils.RespondWithError(w, http.StatusBadRequest, utils.ErrSyncInvalidPayload, "Payload de sincronização inválido.", map[string]any{"raw_error": err.Error()})
		return
	}

	if req.ClientID == "" {
		log.Printf("[SYNC ERROR] PushPull missing client_id user=%s", userID)
		utils.RespondWithError(w, http.StatusBadRequest, utils.ErrSyncInvalidPayload, "client_id é obrigatório para sincronização.", nil)
		return
	}

	res, err := h.syncService.PushPull(r.Context(), userID, req)
	if err != nil {
		log.Printf("[SYNC ERROR] PushPull failed user=%s client=%s err=%v", userID, req.ClientID, err)
		utils.RespondWithError(w, http.StatusInternalServerError, utils.ErrInternalServer, "Falha ao processar sincronização: "+err.Error(), nil)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res)
}

func (h *SyncHandler) Delta(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.RespondWithError(w, http.StatusUnauthorized, utils.ErrAuthUnauthorized, "Usuário não autenticado.", nil)
		return
	}

	sinceRevStr := r.URL.Query().Get("since_revision")
	var sinceRev int64
	if sinceRevStr != "" {
		if val, err := strconv.ParseInt(sinceRevStr, 10, 64); err == nil {
			sinceRev = val
		}
	}

	clientID := r.URL.Query().Get("client_id")

	changes, latestRev, hasMore, err := h.syncService.GetDelta(r.Context(), userID, clientID, sinceRev)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, utils.ErrInternalServer, "Falha ao consultar delta: "+err.Error(), nil)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"latest_revision": latestRev,
		"has_more":        hasMore,
		"server_changes":  changes,
	})
}

func (h *SyncHandler) Status(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.RespondWithError(w, http.StatusUnauthorized, utils.ErrAuthUnauthorized, "Usuário não autenticado.", nil)
		return
	}

	var sinceRev int64
	if sinceRevStr := r.URL.Query().Get("since_revision"); sinceRevStr != "" {
		if val, err := strconv.ParseInt(sinceRevStr, 10, 64); err == nil && val >= 0 {
			sinceRev = val
		}
	}
	clientID := r.URL.Query().Get("client_id")

	res, err := h.syncService.CheckSyncStatus(r.Context(), userID, clientID, sinceRev)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, utils.ErrInternalServer, "Falha ao verificar status de sincronização: "+err.Error(), nil)
		return
	}

	etag := fmt.Sprintf("W/\"sync-%d-%t-%t\"", res.LatestRevision, res.HasChanges, res.ServerReset)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "no-cache")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, res)
}

type ResetDataRequest struct {
	Targets []string `json:"targets,omitempty"`
}

func (h *SyncHandler) Reset(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		utils.RespondWithError(w, http.StatusUnauthorized, utils.ErrAuthUnauthorized, "Usuário não autenticado.", nil)
		return
	}

	var req ResetDataRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	if err := h.syncService.ResetUserData(r.Context(), userID, req.Targets); err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, utils.ErrInternalServer, "Falha ao resetar dados: "+err.Error(), nil)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Base de dados do usuário resetada com sucesso.",
	})
}
