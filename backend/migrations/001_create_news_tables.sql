-- Migration: News & Communication module tables
-- Based on BACKEND_DESIGN.md

-- news_posts: News and message posts
CREATE TABLE IF NOT EXISTS news_posts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id      uuid NOT NULL,
    title           text NOT NULL,
    summary         text NOT NULL,
    content         text NOT NULL,
    category        text NOT NULL,
    priority        text NOT NULL CHECK (priority IN ('normal', 'important', 'critical')),
    is_pinned       boolean NOT NULL DEFAULT false,
    author_id       uuid NOT NULL,
    author_name     text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

-- Indexes for news_posts
CREATE INDEX idx_news_posts_company_created
    ON news_posts (company_id, created_at DESC);

CREATE INDEX idx_news_posts_company_category
    ON news_posts (company_id, category);

CREATE INDEX idx_news_posts_company_priority
    ON news_posts (company_id, priority);

-- news_segments: Target groups/segments
CREATE TABLE IF NOT EXISTS news_segments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id      uuid NOT NULL,
    type            text NOT NULL CHECK (type IN ('all', 'company', 'role', 'custom')),
    role            text,
    name            text NOT NULL
);

CREATE INDEX idx_news_segments_company
    ON news_segments (company_id);

-- news_post_segments: Many-to-many relationship between posts and segments
CREATE TABLE IF NOT EXISTS news_post_segments (
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    segment_id      uuid NOT NULL REFERENCES news_segments(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, segment_id)
);

-- news_comments: Comments on posts
CREATE TABLE IF NOT EXISTS news_comments (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    author_id       uuid NOT NULL,
    author_name     text,
    content         text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_news_comments_post_created
    ON news_comments (post_id, created_at);

-- news_reactions: Reactions (like/love/seen)
CREATE TABLE IF NOT EXISTS news_reactions (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    user_id         uuid NOT NULL,
    type            text NOT NULL CHECK (type IN ('like', 'love', 'seen')),
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uix_news_reactions_post_user_type
    ON news_reactions (post_id, user_id, type);

-- news_read_receipts: Reading tracking
CREATE TABLE IF NOT EXISTS news_read_receipts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id         uuid NOT NULL REFERENCES news_posts(id) ON DELETE CASCADE,
    company_id      uuid NOT NULL,
    user_id         uuid NOT NULL,
    first_read_at   timestamptz NOT NULL DEFAULT now(),
    last_read_at    timestamptz NOT NULL DEFAULT now(),
    read_count      integer NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX uix_news_read_receipts_post_user
    ON news_read_receipts (post_id, user_id);

-- RLS Policies
-- Enable RLS on all news tables
ALTER TABLE news_posts ENABLE ROW LEVEL SECURITY;
ALTER TABLE news_segments ENABLE ROW LEVEL SECURITY;
ALTER TABLE news_comments ENABLE ROW LEVEL SECURITY;
ALTER TABLE news_reactions ENABLE ROW LEVEL SECURITY;
ALTER TABLE news_read_receipts ENABLE ROW LEVEL SECURITY;

-- Create policies for tenant isolation
-- Note: app.current_company_id must be set per request in application code
CREATE POLICY news_posts_tenant_isolation ON news_posts
    USING (company_id = current_setting('app.current_company_id', true)::uuid);

CREATE POLICY news_segments_tenant_isolation ON news_segments
    USING (company_id = current_setting('app.current_company_id', true)::uuid);

CREATE POLICY news_comments_tenant_isolation ON news_comments
    USING (company_id = current_setting('app.current_company_id', true)::uuid);

CREATE POLICY news_reactions_tenant_isolation ON news_reactions
    USING (company_id = current_setting('app.current_company_id', true)::uuid);

CREATE POLICY news_read_receipts_tenant_isolation ON news_read_receipts
    USING (company_id = current_setting('app.current_company_id', true)::uuid);
