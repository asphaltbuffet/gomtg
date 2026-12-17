CREATE INDEX printings_by_card ON printings (card_id);

CREATE INDEX printings_by_number ON printings (set_code, collector_number);

-- When Cards share a name, keep one: the Card's own name before a flavor name, then
-- legal somewhere, then printed first, then the lowest collector number. The last two
-- columns only make ties repeatable.
DELETE FROM names
WHERE (key, card_id) NOT IN (
    SELECT key, card_id
    FROM (
        SELECT
            n.key,
            n.card_id,
            row_number() OVER (
                PARTITION BY n.key
                ORDER BY
                    n.flavor,
                    EXISTS (SELECT 1 FROM legalities AS l WHERE l.card_id = n.card_id) DESC,
                    p.released,
                    CAST(p.collector_number AS INTEGER),
                    p.collector_number,
                    n.card_id
            ) AS place
        FROM names AS n
        INNER JOIN printings AS p ON p.card_id = n.card_id
    )
    WHERE place = 1
);
