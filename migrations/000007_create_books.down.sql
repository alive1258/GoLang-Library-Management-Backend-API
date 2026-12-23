CREATE TABLE IF NOT EXISTS books (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title            VARCHAR(255) NOT NULL,
    isbn             VARCHAR(20) UNIQUE,
    description      TEXT,
    category_id      UUID REFERENCES categories(id) ON DELETE SET NULL,
    publisher_id     UUID REFERENCES publishers(id) ON DELETE SET NULL,
    publication_year INT,
    language         VARCHAR(50),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS book_authors (
    book_id   UUID NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    author_id UUID NOT NULL REFERENCES authors(id) ON DELETE CASCADE,
    PRIMARY KEY (book_id, author_id)
);

CREATE INDEX IF NOT EXISTS idx_books_title ON books(title);
CREATE INDEX IF NOT EXISTS idx_books_category ON books(category_id);
CREATE INDEX IF NOT EXISTS idx_books_publisher ON books(publisher_id);