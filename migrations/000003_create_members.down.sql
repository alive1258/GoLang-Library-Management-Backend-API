CREATE TABLE IF NOT EXISTS members (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    member_code      VARCHAR(50) NOT NULL UNIQUE,
    phone            VARCHAR(20),
    address          TEXT,
    membership_start DATE NOT NULL DEFAULT CURRENT_DATE,
    membership_end   DATE,
    status           VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_members_user ON members(user_id);
CREATE INDEX IF NOT EXISTS idx_members_status ON members(status);