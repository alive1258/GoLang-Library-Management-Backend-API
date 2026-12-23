CREATE TABLE IF NOT EXISTS reservations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    member_id   UUID NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    book_id     UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    status      VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    reserved_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ,

    CONSTRAINT chk_reservation_status CHECK (status IN
        ('PENDING','READY','FULFILLED','CANCELLED','EXPIRED'))
);

CREATE INDEX IF NOT EXISTS idx_reservations_book_status
    ON reservations(book_id, status);

-- A member cannot have two active reservations for the same book
CREATE UNIQUE INDEX IF NOT EXISTS unique_active_reservation
    ON reservations(member_id, book_id)
    WHERE status IN ('PENDING', 'READY');