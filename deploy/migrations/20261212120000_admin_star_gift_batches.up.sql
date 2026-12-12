-- Durable admin batch issuance for collectible Star Gifts.
-- Actual grants continue to use the existing GrantUnique path; these tables
-- only persist the operator's batch request and per-recipient outcomes.

CREATE TABLE admin_star_gift_batches (
    batch_id TEXT PRIMARY KEY,
    creator TEXT NOT NULL,
    gift_id BIGINT NOT NULL REFERENCES star_gift_catalog(gift_id),
    request_fingerprint BYTEA NOT NULL CHECK (octet_length(request_fingerprint) = 32),
    reason TEXT NOT NULL CHECK (length(btrim(reason)) > 0),
    status TEXT NOT NULL CHECK (status IN ('queued', 'running', 'partial', 'completed', 'failed')),
    recipient_count INTEGER NOT NULL CHECK (recipient_count BETWEEN 1 AND 50),
    succeeded_count INTEGER NOT NULL DEFAULT 0 CHECK (succeeded_count >= 0),
    failed_count INTEGER NOT NULL DEFAULT 0 CHECK (failed_count >= 0),
    sold_out_count INTEGER NOT NULL DEFAULT 0 CHECK (sold_out_count >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    CHECK (succeeded_count + failed_count + sold_out_count <= recipient_count)
);

CREATE TABLE admin_star_gift_batch_items (
    batch_id TEXT NOT NULL REFERENCES admin_star_gift_batches(batch_id) ON DELETE CASCADE,
    recipient_user_id BIGINT NOT NULL CHECK (recipient_user_id > 0),
    child_command_id TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL CHECK (status IN ('queued', 'succeeded', 'failed', 'sold_out')),
    attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    gift_instance_id BIGINT,
    error_code TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (batch_id, recipient_user_id)
);

CREATE INDEX admin_star_gift_batches_recent_idx
    ON admin_star_gift_batches (created_at DESC);
CREATE INDEX admin_star_gift_batch_items_status_idx
    ON admin_star_gift_batch_items (batch_id, status, recipient_user_id);
