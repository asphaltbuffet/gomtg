CREATE TABLE info (
    data_date TEXT    NOT NULL, -- when Scryfall made the file, in RFC 3339
    cards     INTEGER NOT NULL,
    printings INTEGER NOT NULL,
    skipped   INTEGER NOT NULL
);

CREATE TABLE cards (
    id             TEXT PRIMARY KEY, -- Scryfall's oracle ID
    name           TEXT    NOT NULL,
    layout         TEXT    NOT NULL,
    mana_value     REAL    NOT NULL,
    color_identity TEXT    NOT NULL,
    produced_mana  TEXT    NOT NULL,
    keywords       TEXT    NOT NULL, -- one per line
    game_changer   INTEGER NOT NULL
) WITHOUT ROWID;

CREATE TABLE faces (
    card_id    TEXT    NOT NULL REFERENCES cards (id),
    position   INTEGER NOT NULL, -- 0 is the front
    name       TEXT    NOT NULL,
    mana_cost  TEXT    NOT NULL,
    type_line  TEXT    NOT NULL,
    rules_text TEXT    NOT NULL,
    power      TEXT    NOT NULL,
    toughness  TEXT    NOT NULL,
    PRIMARY KEY (card_id, position)
) WITHOUT ROWID;

-- A Card has no row for a Format in which it is not legal.
CREATE TABLE legalities (
    card_id TEXT NOT NULL REFERENCES cards (id),
    format  TEXT NOT NULL,
    status  TEXT NOT NULL,
    PRIMARY KEY (card_id, format)
) WITHOUT ROWID;

-- Prices are in cents. NULL means that the price is unknown.
CREATE TABLE printings (
    id               TEXT PRIMARY KEY, -- Scryfall's card ID
    card_id          TEXT    NOT NULL REFERENCES cards (id),
    set_code         TEXT    NOT NULL,
    collector_number TEXT    NOT NULL,
    released         TEXT    NOT NULL,
    border_color     TEXT    NOT NULL,
    digital_only     INTEGER NOT NULL,
    oversized        INTEGER NOT NULL,
    usd              INTEGER,
    usd_foil         INTEGER,
    usd_etched       INTEGER,
    eur              INTEGER,
    eur_foil         INTEGER
) WITHOUT ROWID;

-- Every name that a Card can be found by, as made by card.NameKey.
CREATE TABLE names (
    key     TEXT    NOT NULL,
    card_id TEXT    NOT NULL REFERENCES cards (id),
    flavor  INTEGER NOT NULL, -- 1 for a flavor name, 0 for a name of the Card itself
    PRIMARY KEY (key, card_id)
) WITHOUT ROWID;
