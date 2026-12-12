PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS notifier (
    id INTEGER PRIMARY KEY,
    type VARCHAR(128) NOT NULL,
    name VARCHAR(128) NOT NULL,
    slug VARCHAR(128) NOT NULL,
    url VARCHAR(256) NOT NULL,
    color INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS notifications (
    id INTEGER PRIMARY KEY,
    notifier_id INTEGER NOT NULL,
    message TEXT NOT NULL,
    FOREIGN KEY (notifier_id) REFERENCES notifier (id) ON DELETE CASCADE
);