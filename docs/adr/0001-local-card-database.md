# Local card database instead of live lookups

Card data comes from a local copy of Scryfall's `default_cards` bulk data, not from per-deck API requests with a cache. Once the data is downloaded, every analysis works offline and any card can be looked up, not only those already seen in a deck. The cost is an initial download (77 MiB compressed as of December 2026), an update step, and an indexed local store to maintain.

We use `default_cards` (every English printing) rather than the smaller `oracle_cards` (one printing per card) because prices differ by printing and decklists often name one.

## Considered Options

- **Live lookups only**: simplest, but every command needs the network and refetches the same cards.
- **Live lookups with a local cache**: one or two requests per new deck, but only previously fetched cards are available offline.
