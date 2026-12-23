CREATE TABLE IF NOT EXISTS book_copies (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    book_id    UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    barcode    VARCHAR(100) NOT NULL UNIQUE,
    status     VARCHAR(20) NOT NULL DEFAULT 'AVAILABLE',
    condition  VARCHAR(30) NOT NULL DEFAULT 'GOOD',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_copy_status CHECK (status IN
        ('AVAILABLE','BORROWED','RESERVED','LOST','DAMAGED','MAINTENANCE'))
);

CREATE INDEX IF NOT EXISTS idx_book_copies_book_status
    ON book_copies(book_id, status);