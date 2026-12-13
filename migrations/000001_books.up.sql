create table books
(
    id     int auto_increment primary key,
    author varchar(255) not null,
    book   varchar(255) not null
) engine = InnoDB
  default character set = utf8mb4;
