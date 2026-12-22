ALTER TABLE public.admin_console_users
    DROP CONSTRAINT IF EXISTS admin_console_users_admin_level_check;

ALTER TABLE public.admin_console_users
    DROP COLUMN IF EXISTS admin_level;
