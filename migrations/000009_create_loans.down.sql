CREATE TABLE IF NOT EXISTS loans (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id     UUID NOT NULL REFERENCES members(id) ON DELETE RESTRICT,
    book_copy_id  UUID NOT NULL REFERENCES book_copies(id) ON DELETE RESTRICT,
    issued_by     UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    returned_to   UUID REFERENCES users(id) ON DELETE RESTRICT,
    borrowed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    due_at        TIMESTAMPTZ NOT NULL,
    returned_at   TIMESTAMPTZ,
    status        VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_loan_status CHECK (status IN
        ('ACTIVE','RETURNED','OVERDUE','LOST')),
    CONSTRAINT chk_due_after_borrow CHECK (due_at > borrowed_at)
);

CREATE INDEX IF NOT EXISTS idx_loans_member ON loans(member_id);
CREATE INDEX IF NOT EXISTS idx_loans_due_date ON loans(due_at);
CREATE INDEX IF NOT EXISTS idx_loans_status ON loans(status);

-- Ensure a copy has at most one active/overdue loan
CREATE UNIQUE INDEX IF NOT EXISTS unique_active_loan_per_copy
    ON loans(book_copy_id)
    WHERE status IN ('ACTIVE', 'OVERDUE');