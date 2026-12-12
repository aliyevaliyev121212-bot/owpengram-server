package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"telesrv/internal/admin"
)

// AdminStarGiftBatchStore persists the final outcome of an operator-issued
// batch. Individual child commands remain the source of truth for delivery
// idempotency; this table is the searchable batch-level audit projection.
type AdminStarGiftBatchStore struct {
	pool *pgxpool.Pool
}

func NewAdminStarGiftBatchStore(pool *pgxpool.Pool) *AdminStarGiftBatchStore {
	return &AdminStarGiftBatchStore{pool: pool}
}

func (s *AdminStarGiftBatchStore) SaveStarGiftBatch(
	ctx context.Context,
	commandID, actor string,
	giftID int64,
	reason, status string,
	fingerprint []byte,
	items []admin.StarGiftBatchHistoryItem,
) error {
	if s == nil || s.pool == nil {
		return fmt.Errorf("admin star gift batch store is not configured")
	}
	if len(fingerprint) != 32 || len(items) == 0 || len(items) > admin.MaxStarGiftBatchRecipients {
		return fmt.Errorf("invalid star gift batch history record")
	}

	if status != "running" && status != "partial" && status != "completed" && status != "failed" {
		return fmt.Errorf("invalid star gift batch status %q", status)
	}
	var succeeded, failed int
	for _, item := range items {
		switch item.Status {
		case "queued":
		case "succeeded":
			succeeded++
		case "failed":
			failed++
		default:
			return fmt.Errorf("invalid star gift batch item status %q", item.Status)
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin star gift batch history transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	commandTag, err := tx.Exec(ctx, `
INSERT INTO admin_star_gift_batches (
    batch_id, creator, gift_id, request_fingerprint, reason, status,
    recipient_count, succeeded_count, failed_count, sold_out_count,
    started_at, completed_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 0, now(), CASE WHEN $6 = 'running' THEN NULL ELSE now() END)
ON CONFLICT (batch_id) DO UPDATE SET
    status = EXCLUDED.status,
    succeeded_count = EXCLUDED.succeeded_count,
    failed_count = EXCLUDED.failed_count,
    started_at = COALESCE(admin_star_gift_batches.started_at, now()),
    completed_at = CASE WHEN EXCLUDED.status = 'running' THEN NULL ELSE now() END
WHERE admin_star_gift_batches.request_fingerprint = EXCLUDED.request_fingerprint
  AND admin_star_gift_batches.creator = EXCLUDED.creator
`, commandID, actor, giftID, fingerprint, reason, status, len(items), succeeded, failed)
	if err != nil {
		return fmt.Errorf("save star gift batch header: %w", err)
	}
	if commandTag.RowsAffected() != 1 {
		return fmt.Errorf("batch command ID already belongs to a different request or actor")
	}

	for _, item := range items {
		_, err = tx.Exec(ctx, `
INSERT INTO admin_star_gift_batch_items (
    batch_id, recipient_user_id, child_command_id, status, attempt_count, error_code
) VALUES ($1, $2, $3, $4, CASE WHEN $4 = 'queued' THEN 0 ELSE 1 END, NULLIF($5, ''))
ON CONFLICT (batch_id, recipient_user_id) DO UPDATE SET
    -- A retry starts by persisting the full recipient list as queued. Never
    -- let that initialization erase a result already recorded for a child
    -- command: the deterministic child command ID makes that result durable.
    status = CASE
        WHEN EXCLUDED.status = 'queued' THEN admin_star_gift_batch_items.status
        ELSE EXCLUDED.status
    END,
    attempt_count = CASE
        WHEN EXCLUDED.status = 'queued' THEN admin_star_gift_batch_items.attempt_count
        ELSE GREATEST(admin_star_gift_batch_items.attempt_count, EXCLUDED.attempt_count)
    END,
    error_code = CASE
        WHEN EXCLUDED.status = 'queued' THEN admin_star_gift_batch_items.error_code
        ELSE EXCLUDED.error_code
    END,
    updated_at = CASE
        WHEN EXCLUDED.status = 'queued' THEN admin_star_gift_batch_items.updated_at
        ELSE now()
    END
`, commandID, item.UserID, item.ChildCommandID, item.Status, item.Error)
		if err != nil {
			return fmt.Errorf("save star gift batch recipient %d: %w", item.UserID, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit star gift batch history: %w", err)
	}
	return nil
}
