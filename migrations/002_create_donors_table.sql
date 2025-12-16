-- Create donors table
CREATE TABLE IF NOT EXISTS donors (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    location VARCHAR(500) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create food_items table
CREATE TABLE IF NOT EXISTS food_items (
    id VARCHAR(255) PRIMARY KEY,
    donor_id VARCHAR(255) NOT NULL REFERENCES donors(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create pickups table
CREATE TABLE IF NOT EXISTS pickups (
    id VARCHAR(255) PRIMARY KEY,
    food_item_id VARCHAR(255) NOT NULL REFERENCES food_items(id) ON DELETE CASCADE,
    scheduled_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create ratings table
CREATE TABLE IF NOT EXISTS ratings (
    id SERIAL PRIMARY KEY,
    donor_id VARCHAR(255) NOT NULL REFERENCES donors(id) ON DELETE CASCADE,
    rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_food_items_donor_id ON food_items(donor_id);
CREATE INDEX IF NOT EXISTS idx_pickups_food_item_id ON pickups(food_item_id);
CREATE INDEX IF NOT EXISTS idx_ratings_donor_id ON ratings(donor_id);
