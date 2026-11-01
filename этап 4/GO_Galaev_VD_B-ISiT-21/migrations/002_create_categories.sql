-- Этап 4: категории трат
CREATE TABLE IF NOT EXISTS categories (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT    NOT NULL UNIQUE
);

INSERT OR IGNORE INTO categories (name) VALUES
    ('Еда'),
    ('Транспорт'),
    ('Жильё'),
    ('Развлечения'),
    ('Здоровье'),
    ('Одежда'),
    ('Другое');

-- внешний ключ: каждая трата ссылается на категорию
ALTER TABLE expenses ADD COLUMN category_id INTEGER REFERENCES categories(id);
