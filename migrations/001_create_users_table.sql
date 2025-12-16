-- Create user_type enum
CREATE TYPE user_type AS ENUM ('donor', 'receiver', 'admin');

-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    location_latitude DECIMAL(10, 8) DEFAULT 0,
    location_longitude DECIMAL(11, 8) DEFAULT 0,
    location_address TEXT NOT NULL,
    verified BOOLEAN DEFAULT FALSE,
    rating DECIMAL(3, 2) DEFAULT 0.0,
    type user_type NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index on email for faster lookups
CREATE INDEX idx_users_email ON users(email);

-- Create index on type for filtering donors/receivers
CREATE INDEX idx_users_type ON users(type);
