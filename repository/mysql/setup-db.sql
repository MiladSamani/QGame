CREATE TABLE users
(
    id           int primary key AUTO_CREAMENT,
    name         varchar(255) not null,
    phone_number varchar(255) not null unique,
    created_at   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)