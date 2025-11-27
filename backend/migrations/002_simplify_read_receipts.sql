-- Simplify news_read_receipts for V1
-- Only track "user X has read post Y" per company

-- Drop existing table (safe since we're in early development)
DROP TABLE IF EXISTS news_read_receipts CASCADE;

-- Create simplified read receipts table
CREATE TABLE news_read_receipts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    user_id         uuid NOT NULL,
    company_id      uuid NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

-- Unique constraint: one read per user per post per company
CREATE UNIQUE INDEX uix_news_read_receipts_company_post_user
    ON news_read_receipts (company_id, post_id, user_id);

-- Index for efficient lookups by post
CREATE INDEX idx_news_read_receipts_post
    ON news_read_receipts (post_id);

-- Enable RLS
ALTER TABLE news_read_receipts ENABLE ROW LEVEL SECURITY;

-- RLS policy with both USING and WITH CHECK
CREATE POLICY news_read_receipts_tenant_isolation ON news_read_receipts
    USING (company_id = current_setting('app.current_company_id', true)::uuid)
    WITH CHECK (company_id = current_setting('app.current_company_id', true)::uuid);
