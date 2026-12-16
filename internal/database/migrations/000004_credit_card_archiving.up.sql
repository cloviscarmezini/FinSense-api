-- 000004_credit_card_archiving.up.sql
-- Adds soft-archive fields to credit_cards for multi-platform sync.

ALTER TABLE credit_cards
    ADD COLUMN IF NOT EXISTS is_archived BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_credit_cards_user_archived
    ON credit_cards(user_id, is_archived)
    WHERE deleted_at IS NULL;
