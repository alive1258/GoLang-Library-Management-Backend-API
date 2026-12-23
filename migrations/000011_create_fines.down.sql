CREATE TABLE IF NOT EXISTS fines (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    loan_id     UUID NOT NULL REFERENCES loans(id) ON DELETE CASCADE,
    member_id   UUID NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    amount      NUMERIC(10,2) NOT NULL,
    paid_amount NUMERIC(10,2) NOT NULL DEFAULT 0,
    status      VARCHAR(20) NOT NULL DEFAULT 'UNPAID',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_fine_amount CHECK (amount >= 0),
    CONSTRAINT chk_paid_amount CHECK (paid_amount >= 0),
    CONSTRAINT chk_fine_status CHECK (status IN
        ('UNPAID','PARTIALLY_PAID','PAID','WAIVED'))
);

CREATE TABLE IF NOT EXISTS payments (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    fine_id    UUID NOT NULL REFERENCES fines(id) ON DELETE CASCADE,
    amount     NUMERIC(10,2) NOT NULL,
    paid_by    UUID REFERENCES users(id) ON DELETE SET NULL,
    paid_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    note       TEXT,

    CONSTRAINT chk_payment_amount CHECK (amount > 0)
);

CREATE INDEX IF NOT EXISTS idx_fines_member ON fines(member_id);
CREATE INDEX IF NOT EXISTS idx_fines_status ON fines(status);