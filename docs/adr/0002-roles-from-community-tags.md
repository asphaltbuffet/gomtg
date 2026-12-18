# Card roles come from community tags, not rules text

> Superseded by [ADR 0003](0003-roles-from-rules-text.md).

A card's roles (Ramp, Card Draw, Spot Removal, and so on) are derived from Scryfall's `oracle_tags` bulk data, with each role defined as a fixed set of tags. Matching patterns against rules text is the obvious approach and needs no extra data, but it misses common staples: wording such as "search your library for up to two basic land cards" or "target player draws two cards" slips past simple patterns, and the patterns need endless upkeep.

## Consequences

- Cards the community has not tagged yet have no role. We show that and do not guess from the text, because two classification systems could disagree.
- Some tags mislead (Path to Exile is tagged as ramp because it gives the opponent a land), so we keep a short built-in list of corrections.
- A role is a root tag and the tags below it, minus the cards under a few excluded tags, such as land tutors for Tutor. The exclusion is on cards, because the community often tags one card both ways: Wrath of God is tagged as removal of creatures and as a sweeper.
