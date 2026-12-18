# Card roles come from rules text and the deck's categories

A card's roles (Ramp, Card Draw, Spot Removal, and so on) are computed from the card's own data: its rules text, type line, and produced mana. A category in the exported decklist, such as Archidekt's `[Removal]`, adds a role to that card when it names one, and never removes a role. This replaces [ADR 0002](0002-roles-from-community-tags.md), which derived roles from Scryfall's community tags.

Tags failed on real decks. A 60-card white deck had 27 spells with no role, and the tags that did match were wrong in places: Pentarch Ward was tagged as card draw, and Palace Guard was missed. Each tag is one contributor's opinion, and nobody maintains tags for this tool's Roles. Fixing a wrong tag needed a corrections list that grew with every deck.

## Consequences

- Roles are a pure function of card data, so `sync` downloads one file again and no table of roles is stored. The classifier is covered by tests that run real rules text.
- The patterns need upkeep. ADR 0002 rejected this for that reason, and we accept it: the upkeep is visible in our tests, while a wrong community tag is not.
- A card's Roles can be explained from its text. A deck builder may assign categories by default, and they can be wrong, so they add roles and never remove them.
- Protection means a card that keeps you or your other permanents from being removed or targeted. A creature that only protects itself, such as one with protection from a color, is not Protection.
- There is no list of corrections by card name. A wrong Role is fixed in the rules, with a test that uses the card's real text, so it is fixed for every card of the same wording.
