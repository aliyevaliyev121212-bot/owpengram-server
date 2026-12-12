package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"telesrv/internal/admin"
)

type giveStarGiftBatchAPIRequest struct {
	CommandID            string      `json:"command_id"`
	Reason               string      `json:"reason"`
	Confirm              bool        `json:"confirm"`
	RecipientUserIDs     []flexInt64 `json:"recipient_user_ids"`
	GiftID               flexInt64   `json:"gift_id"`
	HideName             bool        `json:"hide_name"`
	Message              string      `json:"message"`
	Upgrade              bool        `json:"upgrade"`
	ModelAttributeID     flexInt64   `json:"model_attribute_id"`
	PatternAttributeID   flexInt64   `json:"pattern_attribute_id"`
	BackdropAttributeID  flexInt64   `json:"backdrop_attribute_id"`
}

func (s *server) handleGiveStarGiftBatchAPI(w http.ResponseWriter, r *http.Request) {
	var body giveStarGiftBatchAPIRequest
	if !decodeAction(w, r, &body) {
		return
	}
	userIDs := make([]int64, len(body.RecipientUserIDs))
	for i, id := range body.RecipientUserIDs {
		userIDs[i] = id.Int64()
	}
	req := admin.GiveStarGiftBatchRequest{
		CommandMeta: admin.CommandMeta{
			CommandID: s.commandMetaFromAPI(r, body.CommandID, body.Reason, body.Confirm, "give-star-gift-batch").CommandID,
			Actor: actorFromContext(r.Context()),
			Reason: body.Reason,
			DryRun: !body.Confirm,
		},
		RecipientUserIDs: userIDs,
		GiftID: body.GiftID.Int64(),
		HideName: body.HideName,
		Message: body.Message,
		Upgrade: body.Upgrade,
		ModelAttributeID: body.ModelAttributeID.Int64(),
		PatternAttributeID: body.PatternAttributeID.Int64(),
		BackdropAttributeID: body.BackdropAttributeID.Int64(),
	}
	result, err := s.callAdminGiftBatchAPI(r.Context(), "/v1/star-gift-catalog/give-batch", req)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(result)
}

func (s *server) callAdminGiftBatchAPI(ctx context.Context, apiPath string, payload any) (admin.StarGiftBatchResult, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return admin.StarGiftBatchResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.AdminAPIURL+apiPath, bytes.NewReader(body))
	if err != nil {
		return admin.StarGiftBatchResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.AdminAPIToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return admin.StarGiftBatchResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var result admin.StarGiftBatchResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return result, fmt.Errorf("admin api %s: status=%d body=%s", apiPath, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("admin api %s: status=%d", apiPath, resp.StatusCode)
	}
	return result, nil
}
