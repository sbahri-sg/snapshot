CREATE TABLE IF NOT EXISTS screenshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    url TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    file_path TEXT,
    file_url TEXT,
    file_size BIGINT DEFAULT 0,
    width INT NOT NULL DEFAULT 1280,
    height INT NOT NULL DEFAULT 720,
    format VARCHAR(10) NOT NULL DEFAULT 'png',
    full_page BOOLEAN NOT NULL DEFAULT false,
    device VARCHAR(50),
    wait_for VARCHAR(100),
    delay_ms INT DEFAULT 0,
    error_message TEXT,
    duration_ms INT DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_screenshots_user_id ON screenshots(user_id);
CREATE INDEX IF NOT EXISTS idx_screenshots_status ON screenshots(status);
CREATE INDEX IF NOT EXISTS idx_screenshots_created_at ON screenshots(created_at);
