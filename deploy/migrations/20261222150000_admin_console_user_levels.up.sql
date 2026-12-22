-- Persist the four Admin tiers separately from their effective permission list.
-- Existing named operators start at Level 1 (least privilege); the built-in
-- break-glass Owner remains outside this table and is not assigned a tier.
ALTER TABLE public.admin_console_users
    ADD COLUMN IF NOT EXISTS admin_level smallint NOT NULL DEFAULT 1;

ALTER TABLE public.admin_console_users
    DROP CONSTRAINT IF EXISTS admin_console_users_admin_level_check;

ALTER TABLE public.admin_console_users
    ADD CONSTRAINT admin_console_users_admin_level_check
    CHECK (admin_level BETWEEN 1 AND 4);
