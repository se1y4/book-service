-- REPLACE INTO делает сид идемпотентным: повторный make load_seeds
-- не падает с duplicate key (id — первичный ключ).
replace into books (id, author, book) values
    (1, 'Robert C. Martin', 'Clean Code'),
    (2, 'Andrew Hunt, David Thomas', 'The Pragmatic Programmer'),
    (3, 'Eric Evans', 'Domain-Driven Design'),
    (4, 'Martin Fowler', 'Refactoring'),
    (5, 'Rob Pike, Ken Thompson', 'The Go Programming Language'),
    (6, 'Jon Bodner', 'Go in Action'),
    (7, 'Fred Brooks', 'The Mythical Man-Month'),
    (8, 'Martin Kleppmann', 'Designing Data-Intensive Applications'),
    (9, 'Sam Newman', 'Building Microservices'),
    (10, 'Yegor Bugayenko', 'The Craft of Coding');
