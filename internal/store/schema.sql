-- Public site schema for Steve Eubanks Press.
--
-- SQLite stores BOOLEAN as 0/1. Dates and timestamps are ISO-8601 text
-- (YYYY-MM-DD, or YYYY-MM-DDTHH:MM:SSZ) so the Go code can scan them as
-- strings without a time-zone library in the queries.
--
-- sqlc reads this file. The goose Up section in migrations/00001_schema.sql
-- is the same text; store tests fail if the two drift.

CREATE TABLE users (
    id INTEGER PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    full_name TEXT NOT NULL DEFAULT '',
    hashed_password TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT 1,
    is_superuser BOOLEAN NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE books (
    id INTEGER PRIMARY KEY,
    title TEXT NOT NULL,
    subtitle TEXT,
    slug TEXT NOT NULL UNIQUE,
    description TEXT,
    cover_image_url TEXT,
    publisher TEXT,
    publication_date TEXT,
    isbn TEXT,
    page_count INTEGER,
    amazon_url TEXT,
    barnes_noble_url TEXT,
    bookshop_url TEXT,
    publisher_url TEXT,
    audiobook_url TEXT,
    is_featured BOOLEAN NOT NULL DEFAULT 0,
    is_published BOOLEAN NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE INDEX idx_books_title ON books (title);
CREATE INDEX idx_books_published_sort ON books (is_published, sort_order);

CREATE TABLE tags (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE book_tags (
    book_id INTEGER NOT NULL,
    tag_id INTEGER NOT NULL,
    PRIMARY KEY (book_id, tag_id),
    FOREIGN KEY (book_id) REFERENCES books (id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id) REFERENCES tags (id) ON DELETE CASCADE
);

CREATE TABLE press_mentions (
    id INTEGER PRIMARY KEY,
    outlet TEXT NOT NULL,
    headline TEXT NOT NULL,
    pull_quote TEXT,
    url TEXT,
    published_on TEXT,
    book_id INTEGER,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    FOREIGN KEY (book_id) REFERENCES books (id) ON DELETE SET NULL
);

CREATE INDEX idx_press_mentions_book ON press_mentions (book_id);

-- Optional editable copy for About and Contact. The admin UI that writes
-- these rows is a later PR; the public pages only read them.
CREATE TABLE pages (
    id INTEGER PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
);

CREATE INDEX idx_sessions_user ON sessions (user_id);
CREATE INDEX idx_sessions_expires ON sessions (expires_at);
