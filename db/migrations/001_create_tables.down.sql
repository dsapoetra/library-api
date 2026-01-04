-- Drop triggers
DROP TRIGGER IF EXISTS update_borrowings_updated_at ON borrowings;
DROP TRIGGER IF EXISTS update_members_updated_at ON members;
DROP TRIGGER IF EXISTS update_books_updated_at ON books;
DROP TRIGGER IF EXISTS update_authors_updated_at ON authors;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop indexes
DROP INDEX IF EXISTS idx_borrowings_status;
DROP INDEX IF EXISTS idx_borrowings_member_id;
DROP INDEX IF EXISTS idx_borrowings_book_id;
DROP INDEX IF EXISTS idx_members_membership_id;
DROP INDEX IF EXISTS idx_members_email;
DROP INDEX IF EXISTS idx_books_genre;
DROP INDEX IF EXISTS idx_books_isbn;
DROP INDEX IF EXISTS idx_books_author_id;

-- Drop tables in reverse order (due to foreign key constraints)
DROP TABLE IF EXISTS borrowings;
DROP TABLE IF EXISTS members;
DROP TABLE IF EXISTS books;
DROP TABLE IF EXISTS authors;
