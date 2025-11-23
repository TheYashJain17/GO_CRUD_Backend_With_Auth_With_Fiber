CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS users(

    id UUID PRIMARY KEY default uuid_generate_v4(),
    Name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    password VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ default NOW()

);

CREATE TABLE IF NOT EXISTS items(

    id UUID PRIMARY KEY default uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES users(id),
    title VARCHAR(100) default '',
    description TEXT default '',
    created_at TIMESTAMPTZ default NOW()

)