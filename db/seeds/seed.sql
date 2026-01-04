-- Seed data for authors
INSERT INTO authors (name, bio, country, birth_date) VALUES
('J.K. Rowling', 'British author, best known for the Harry Potter fantasy series.', 'United Kingdom', '1965-07-31'),
('George R.R. Martin', 'American novelist and short story writer, screenwriter, and television producer.', 'United States', '1948-09-20'),
('J.R.R. Tolkien', 'English writer, poet, philologist, and academic, best known as the author of The Hobbit and The Lord of the Rings.', 'United Kingdom', '1892-01-03'),
('Agatha Christie', 'English writer known for her 66 detective novels and 14 short story collections.', 'United Kingdom', '1890-09-15'),
('Stephen King', 'American author of horror, supernatural fiction, suspense, crime, science-fiction, and fantasy novels.', 'United States', '1947-09-21'),
('Paulo Coelho', 'Brazilian lyricist and novelist, best known for his novel The Alchemist.', 'Brazil', '1947-08-24'),
('Dan Brown', 'American author best known for his thriller novels, including The Da Vinci Code.', 'United States', '1964-06-22'),
('Haruki Murakami', 'Japanese writer whose works have been described as easily accessible yet profoundly complex.', 'Japan', '1949-01-12');

-- Seed data for books
INSERT INTO books (title, isbn, author_id, publication_year, genre, total_copies, available_copies, description) VALUES
('Harry Potter and the Philosopher''s Stone', '978-0747532699', 1, 1997, 'Fantasy', 5, 3, 'The first novel in the Harry Potter series follows Harry Potter, a young wizard who discovers his magical heritage.'),
('Harry Potter and the Chamber of Secrets', '978-0747538493', 1, 1998, 'Fantasy', 4, 4, 'The second installment in the Harry Potter series.'),
('A Game of Thrones', '978-0553103540', 2, 1996, 'Fantasy', 3, 1, 'The first book in A Song of Ice and Fire series.'),
('A Clash of Kings', '978-0553108033', 2, 1998, 'Fantasy', 3, 2, 'The second book in A Song of Ice and Fire series.'),
('The Hobbit', '978-0547928227', 3, 1937, 'Fantasy', 6, 5, 'A fantasy novel that follows the quest of home-loving Bilbo Baggins.'),
('The Fellowship of the Ring', '978-0547928210', 3, 1954, 'Fantasy', 4, 2, 'The first volume in The Lord of the Rings.'),
('Murder on the Orient Express', '978-0062693662', 4, 1934, 'Mystery', 4, 3, 'A detective novel featuring Hercule Poirot.'),
('Death on the Nile', '978-0062073556', 4, 1937, 'Mystery', 3, 3, 'Another Hercule Poirot mystery set in Egypt.'),
('The Shining', '978-0307743657', 5, 1977, 'Horror', 5, 4, 'A horror novel about a family in an isolated hotel.'),
('It', '978-1501142970', 5, 1986, 'Horror', 4, 2, 'A horror novel about a group of kids facing an evil entity.'),
('The Alchemist', '978-0062315007', 6, 1988, 'Fiction', 7, 6, 'A philosophical book about following your dreams.'),
('The Da Vinci Code', '978-0307474278', 7, 2003, 'Thriller', 5, 3, 'A mystery thriller novel involving a conspiracy.'),
('Angels & Demons', '978-0671027360', 7, 2000, 'Thriller', 4, 4, 'A mystery thriller featuring Robert Langdon.'),
('Norwegian Wood', '978-0375704024', 8, 1987, 'Fiction', 3, 2, 'A nostalgic story of loss and burgeoning sexuality.'),
('Kafka on the Shore', '978-1400079278', 8, 2002, 'Fiction', 3, 3, 'A metaphysical reality novel about two characters.');

-- Seed data for members
INSERT INTO members (first_name, last_name, email, phone, address, membership_id, status) VALUES
('John', 'Doe', 'john.doe@email.com', '+1234567890', '123 Main St, New York, NY', 'MEM001', 'active'),
('Jane', 'Smith', 'jane.smith@email.com', '+1234567891', '456 Oak Ave, Los Angeles, CA', 'MEM002', 'active'),
('Michael', 'Johnson', 'michael.j@email.com', '+1234567892', '789 Pine Rd, Chicago, IL', 'MEM003', 'active'),
('Emily', 'Williams', 'emily.w@email.com', '+1234567893', '321 Elm St, Houston, TX', 'MEM004', 'active'),
('David', 'Brown', 'david.b@email.com', '+1234567894', '654 Maple Dr, Phoenix, AZ', 'MEM005', 'active'),
('Sarah', 'Davis', 'sarah.d@email.com', '+1234567895', '987 Cedar Ln, Philadelphia, PA', 'MEM006', 'inactive'),
('Robert', 'Miller', 'robert.m@email.com', '+1234567896', '147 Birch Blvd, San Antonio, TX', 'MEM007', 'active'),
('Lisa', 'Wilson', 'lisa.w@email.com', '+1234567897', '258 Spruce St, San Diego, CA', 'MEM008', 'active');

-- Seed data for borrowings
INSERT INTO borrowings (book_id, member_id, borrow_date, due_date, return_date, status, fine) VALUES
(1, 1, CURRENT_TIMESTAMP - INTERVAL '20 days', CURRENT_TIMESTAMP - INTERVAL '6 days', CURRENT_TIMESTAMP - INTERVAL '5 days', 'returned', 0.00),
(1, 2, CURRENT_TIMESTAMP - INTERVAL '10 days', CURRENT_TIMESTAMP + INTERVAL '4 days', NULL, 'borrowed', 0.00),
(3, 1, CURRENT_TIMESTAMP - INTERVAL '15 days', CURRENT_TIMESTAMP + INTERVAL '1 day', NULL, 'borrowed', 0.00),
(3, 3, CURRENT_TIMESTAMP - INTERVAL '25 days', CURRENT_TIMESTAMP - INTERVAL '11 days', NULL, 'overdue', 5.50),
(6, 4, CURRENT_TIMESTAMP - INTERVAL '8 days', CURRENT_TIMESTAMP + INTERVAL '6 days', NULL, 'borrowed', 0.00),
(6, 5, CURRENT_TIMESTAMP - INTERVAL '18 days', CURRENT_TIMESTAMP - INTERVAL '4 days', CURRENT_TIMESTAMP - INTERVAL '2 days', 'returned', 1.00),
(10, 6, CURRENT_TIMESTAMP - INTERVAL '12 days', CURRENT_TIMESTAMP + INTERVAL '2 days', NULL, 'borrowed', 0.00),
(12, 7, CURRENT_TIMESTAMP - INTERVAL '14 days', CURRENT_TIMESTAMP, NULL, 'borrowed', 0.00),
(14, 8, CURRENT_TIMESTAMP - INTERVAL '9 days', CURRENT_TIMESTAMP + INTERVAL '5 days', NULL, 'borrowed', 0.00),
(1, 3, CURRENT_TIMESTAMP - INTERVAL '30 days', CURRENT_TIMESTAMP - INTERVAL '16 days', CURRENT_TIMESTAMP - INTERVAL '14 days', 'returned', 1.00);
