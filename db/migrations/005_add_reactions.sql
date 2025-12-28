-- Create reactions table for user reactions to items and posts
-- We use target_type and target_id to support both items and posts
CREATE TABLE IF NOT EXISTS reactions (
    id TEXT PRIMARY KEY,
    target_type TEXT NOT NULL CHECK (target_type IN ('item', 'post')),
    target_id TEXT NOT NULL,
    user_github_id TEXT NOT NULL,
    reaction_type TEXT NOT NULL CHECK (reaction_type IN ('plus_one', 'minus_one', 'under_review', 'not_an_erratum')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_github_id) REFERENCES users(github_id) ON DELETE CASCADE,
    UNIQUE(target_type, target_id, user_github_id)
);

-- Create index for faster lookups
CREATE INDEX IF NOT EXISTS idx_reactions_target ON reactions(target_type, target_id);
CREATE INDEX IF NOT EXISTS idx_reactions_user_github_id ON reactions(user_github_id);
