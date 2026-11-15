CREATE TABLE IF NOT EXISTS categories (id INTEGER PRIMARY KEY AUTOINCREMENT, 
                                    name_category VARCHAR(50));
CREATE TABLE IF NOT EXISTS expenses (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER, 
                                amount INTEGER, description VARCHAR(50), date DATE, 
                                category_id INTEGER REFERENCES categories(id));
INSERT INTO categories (name_category) VALUES ('холодильник');

CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY AUTOINCREMENT,
                                email VARCHAR(100) UNIQUE NOT NULL, password_hash TEXT NOT NULL)
 