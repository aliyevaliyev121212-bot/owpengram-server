package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// MaxStarGiftBatchRecipients is the hard server-side cap for one manual batch.
const MaxStarGiftBatchRecipients = 50

// GiveStarGiftBatchRequest issues one catalog gift to a bounded list of users.
// Each recipient is executed through GiveStarGift with a deterministic child
// command ID, so a retry replays the existing audited command instead of
// issuing the same gift twice.
type GiveStarGiftBatchRequest struct {
	CommandMeta
	RecipientUserIDs []int64 `json:"recipient_user_ids"`
	GiftID           int64   `json:"gift_id,string"`
	HideName         bool    `json:"hide_name"`
	Message          string  `json:"message"`
	Upgrade          bool    `json:"upgrade"`
	ModelAttributeID int64   `json:"model_attribute_id,string"`
	PatternAttributeID int64 `json:"pattern_attribute_id,string"`
	BackdropAttributeID int64 `json:"backdrop_attribute_id,string"`
}

type StarGiftBatchItemResult struct {
	UserID int64         `json:"user_id,string"`
	Result CommandResult `json:"result"`
	Error  string        `json:"error,omitempty"`
}

type StarGiftBatchResult struct {
	Status        string                     `json:"status"`
	RecipientCount int                       `json:"recipient_count"`
	SucceededCount int                       `json:"succeeded_count"`
	FailedCount    int                       `json:"failed_count"`
	Items          []StarGiftBatchItemResult `json:"items"`
}

func starGiftBatchChildCommandID(parent string, userID int64) string {
	sum := sha256.Sum256([]byte("veyra-star-gift-batch-v1:" + parent + ":" + strconv.FormatInt(userID, 10)))
	return "gift-batch-" + hex.EncodeToString(sum[:])
}

// GiveStarGiftBatch processes up to 50 recipients. It intentionally continues
// after an individual failure and reports each result. The underlying single
// gift command owns audit logging and idempotent delivery.
func (s *Service) GiveStarGiftBatch(ctx context.Context, req GiveStarGiftBatchRequest) (StarGiftBatchResult, error) {
	if s == nil {
		return StarGiftBatchResult{}, fmt.Errorf("admin service is not configured")
	}
	if req.GiftID <= 0 {
		return StarGiftBatchResult{}, fmt.Errorf("gift_id is required")
	}
	if len(req.RecipientUserIDs) == 0 || len(req.RecipientUserIDs) > MaxStarGiftBatchRecipients {
		return StarGiftBatchResult{}, fmt.Errorf("recipient_user_ids must contain between 1 and %d users", MaxStarGiftBatchRecipients)
	}
	req.CommandID = strings.TrimSpace(req.CommandID)
	if req.CommandID == "" || len(req.CommandID) > maxCommandIDLength {
		return StarGiftBatchResult{}, fmt.Errorf("command_id is required and must be <= %d bytes", maxCommandIDLength)
	}
	seen := make(map[int64]struct{}, len(req.RecipientUserIDs))
	for _, id := range req.RecipientUserIDs {
		if id <= 0 {
			return StarGiftBatchResult{}, fmt.Errorf("recipient user IDs must be positive")
		}
		if _, ok := seen[id]; ok {
			return StarGiftBatchResult{}, fmt.Errorf("duplicate recipient user_id %d", id)
		}
		seen[id] = struct{}{}
	}

	fingerprintInput := struct {
		GiftID int64
		Recipients []int64
		HideName bool
		Message string
		Upgrade bool
		Model, Pattern, Backdrop int64
	}{req.GiftID, req.RecipientUserIDs, req.HideName, req.Message, req.Upgrade, req.ModelAttributeID, req.PatternAttributeID, req.BackdropAttributeID}
	encoded, _ := json.Marshal(fingerprintInput)
	fingerprint := sha256.Sum256(encoded)

	out := StarGiftBatchResult{
		Status: "completed",
		RecipientCount: len(req.RecipientUserIDs),
		Items: make([]StarGiftBatchItemResult, 0, len(req.RecipientUserIDs)),
	}
	if req.DryRun { out.Status = "dry_run" }

	persist := func(batchStatus string) error {
		if req.DryRun || s.starGiftBatchHistory == nil { return nil }
		completed := make(map[int64]StarGiftBatchItemResult, len(out.Items))
		for _, item := range out.Items { completed[item.UserID] = item }
		history := make([]StarGiftBatchHistoryItem, 0, len(req.RecipientUserIDs))
		for _, userID := range req.RecipientUserIDs {
			item, ok := completed[userID]
			status, message := "queued", ""
			if ok {
				status = "succeeded"
				if item.Error != "" || item.Result.Status == "failed" { status, message = "failed", item.Error }
			}
			history = append(history, StarGiftBatchHistoryItem{UserID: userID, ChildCommandID: starGiftBatchChildCommandID(req.CommandID, userID), Status: status, Error: message})
		}
		return s.starGiftBatchHistory.SaveStarGiftBatch(ctx, req.CommandID, req.Actor, req.GiftID, req.Reason, batchStatus, fingerprint[:], history)
	}
	if err := persist("running"); err != nil { return out, fmt.Errorf("could not initialize gift batch history: %w", err) }

	for _, userID := range req.RecipientUserIDs {
		child := GiveStarGiftRequest{
			CommandMeta: CommandMeta{CommandID: starGiftBatchChildCommandID(req.CommandID, userID), Actor: req.Actor, Reason: req.Reason, DryRun: req.DryRun},
			UserID: userID, GiftID: req.GiftID, HideName: req.HideName, Message: req.Message, Upgrade: req.Upgrade,
			ModelAttributeID: req.ModelAttributeID, PatternAttributeID: req.PatternAttributeID, BackdropAttributeID: req.BackdropAttributeID,
		}
		result, err := s.GiveStarGift(ctx, child)
		item := StarGiftBatchItemResult{UserID: userID, Result: result}
		if err != nil || result.Status == "failed" {
			item.Error = result.Error
			if err != nil { item.Error = err.Error() }
			if item.Error == "" { item.Error = "recipient command previously failed" }
			out.FailedCount++
		} else { out.SucceededCount++ }
		out.Items = append(out.Items, item)
		if err := persist("running"); err != nil { return out, fmt.Errorf("gift processed but recipient history could not be saved: %w", err) }
	}
	if out.FailedCount > 0 {
		if out.SucceededCount > 0 { out.Status = "partial" } else { out.Status = "failed" }
	}
	if err := persist(out.Status); err != nil { return out, fmt.Errorf("gifts processed but final batch history could not be saved: %w", err) }
	return out, nil
}
