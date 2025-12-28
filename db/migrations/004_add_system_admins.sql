-- Create system_admins table to manage system administrators via UI
CREATE TABLE IF NOT EXISTS system_admins (
    github_id TEXT PRIMARY KEY,
    added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (github_id) REFERENCES users(github_id) ON DELETE CASCADE
);

-- Create index for faster lookups
CREATE INDEX IF NOT EXISTS idx_system_admins_github_id ON system_admins(github_id);
