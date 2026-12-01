-- 000003_profiles_and_investments.up.sql
-- Multi-profile workspaces (financial_profiles + profile_id scoping + bidirectional transfer metadata)
-- and decoupled investment calculation flag (include_in_calculations).

CREATE TABLE IF NOT EXISTS financial_profiles (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(150) NOT NULL,
    icon VARCHAR(100) NOT NULL DEFAULT 'person.fill',
    accent_color_hex VARCHAR(9) NOT NULL DEFAULT '#2DD4BF',
    is_main BOOLEAN NOT NULL DEFAULT FALSE,
    internal_account_id UUID,
    is_archived BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_financial_profiles_user ON financial_profiles(user_id) WHERE deleted_at IS NULL;

ALTER TABLE bank_accounts ADD COLUMN IF NOT EXISTS profile_id UUID;
ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS profile_id UUID;
ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS target_profile_id UUID;
ALTER TABLE financial_transactions ADD COLUMN IF NOT EXISTS linked_profile_transaction_id UUID;
ALTER TABLE category_provisions ADD COLUMN IF NOT EXISTS profile_id UUID;
ALTER TABLE category_quota_rules ADD COLUMN IF NOT EXISTS profile_id UUID;

CREATE INDEX IF NOT EXISTS idx_bank_accounts_profile ON bank_accounts(user_id, profile_id) WHERE deleted_at IS NULL AND profile_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_transactions_profile ON financial_transactions(user_id, profile_id) WHERE deleted_at IS NULL AND profile_id IS NOT NULL;

ALTER TABLE investment_items ADD COLUMN IF NOT EXISTS include_in_calculations BOOLEAN;
UPDATE investment_items SET include_in_calculations = show_in_consolidated WHERE include_in_calculations IS NULL;
ALTER TABLE investment_items ALTER COLUMN include_in_calculations SET DEFAULT TRUE;
ALTER TABLE investment_items ALTER COLUMN include_in_calculations SET NOT NULL;
