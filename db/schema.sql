create table if not exists submits (
    id INTEGER not null primary key autoincrement,
    lab INTEGER NOT NULL,
    step INTEGER NOT NULL,
    srn TEXT NOT NULL,
    is_correct INTEGER NOT NULL,
    timestamp datetime NOT NULL default (unixepoch('now')),
    MACaddress TEXT,
    message TEXT
);