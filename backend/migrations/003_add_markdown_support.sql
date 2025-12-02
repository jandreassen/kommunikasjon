-- Migration: Add Markdown support to news_posts
-- Adds content_markdown and content_html columns

-- Add new columns for markdown support
ALTER TABLE news_posts
  ADD COLUMN IF NOT EXISTS content_markdown text,
  ADD COLUMN IF NOT EXISTS content_html text;

-- Migrate existing content to markdown column
UPDATE news_posts
SET content_markdown = content
WHERE content_markdown IS NULL;

-- Create index for full-text search on HTML content (optional)
CREATE INDEX IF NOT EXISTS idx_news_posts_content_search
  ON news_posts USING GIN (to_tsvector('norwegian', content_html));

-- Note: content column will be kept for backward compatibility
-- but new posts should use content_markdown as source
