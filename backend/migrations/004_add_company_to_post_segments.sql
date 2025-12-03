-- Migration: Add company_id to news_post_segments for RLS
-- This fixes the issue where backend cannot insert segments because the table lacks company_id

-- Add company_id column to news_post_segments
ALTER TABLE news_post_segments
ADD COLUMN company_id uuid NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

-- Create index for company-based queries
CREATE INDEX idx_news_post_segments_company
    ON news_post_segments (company_id);

-- Enable RLS on news_post_segments
ALTER TABLE news_post_segments ENABLE ROW LEVEL SECURITY;

-- Create policy for tenant isolation
CREATE POLICY news_post_segments_tenant_isolation ON news_post_segments
    USING (company_id = current_setting('app.current_company_id', true)::uuid);

-- Update existing records to use the company_id from their associated post
UPDATE news_post_segments nps
SET company_id = np.company_id
FROM news_posts np
WHERE nps.post_id = np.id;

-- Remove default constraint now that existing data is migrated
ALTER TABLE news_post_segments
ALTER COLUMN company_id DROP DEFAULT;
