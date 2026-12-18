# gomtg

Analysis of Magic: The Gathering decks: what a deck contains, whether it is legal, how well it functions, and what it costs.

## Language

**Card**:
A distinct Magic card as defined by its rules: name, mana cost, rules text, legality, and color identity. A **Card** has one or more **Printings**. Tokens, emblems, art cards, planes, schemes, and other objects that cannot go in a **Deck** are not **Cards**; joke and playtest cards are, though no **Format** allows them.
_Avoid_: Oracle card, unique card

**Printing**:
One published version of a **Card**, identified by set and collector number. Prices belong to a **Printing**, never to a **Card**.
_Avoid_: Version, edition, print

**Deck**:
The cards a player brings to a game: a main deck, up to two **Commanders** where the **Format** uses them, and an optional **Sideboard**.
_Avoid_: List

**Decklist**:
The text describing a **Deck**, as exported from a deck-building site or game client.
_Avoid_: Deck (when the text is meant), export

**Format**:
A named set of rules for building a **Deck**: its size, how many copies of a **Card** it may have, which **Cards** are legal, and whether it has a **Commander**. Examples are Standard, Modern, and the Commander format.
_Avoid_: Output format (say table or JSON output), game mode

**Commander**:
One of the one or two **Cards** that lead a **Deck** and start the game outside the **Library**. A **Card** is the **Commander** because the **Deck** names it so; whether it may be one is a separate question, answered by its rules and the **Format**.
_Avoid_: General

**Pair**:
Two **Commanders** that the rules let lead one **Deck** together, by any pairing mechanic: Partner, Partner with, Friends forever, Choose a Background, or Doctor's companion.
_Avoid_: Partners, co-commanders

**Library**:
The cards a player draws from: the main deck minus any **Commander**. All draw odds are computed over the **Library**.
_Avoid_: Draw pile, deck (when odds are meant)

**Hit**:
A card in the **Library** that counts as what the player wants to draw, such as any copy of one **Card** or any **Land**.
_Avoid_: Copy (unless every card wanted is the same **Card**), out, success

**Opening Hand**:
The seven cards a player draws before turn 1, counted before any are put back for a mulligan.
_Avoid_: Starting hand, kept hand (what is left after cards are put back)

**Sideboard**:
Cards listed outside the main deck. They count toward legality and nothing else.
_Avoid_: Maybeboard (cards under consideration, which are not part of the **Deck**)

**Role**:
A job a **Card** does in a **Deck**: Ramp, Card Draw, Spot Removal, Counterspell, Board Wipe, Tutor, or Protection. A **Card** has zero or more **Roles**, so role counts can add up to more than the size of the **Deck**.
_Avoid_: tag (a tag is Scryfall's; a **Role** is ours), function

**Category**:
A label on a **Card** in an exported decklist, such as `[Removal]` in Archidekt. The player may have set it, or the deck builder may have assigned it by default. When it names a **Role**, the **Card** has that **Role** in addition to the ones its rules text gives it; a **Category** never takes a **Role** away.
_Avoid_: Role (a **Category** comes from the deck builder; a **Role** is ours)

**Land**:
A **Card** whose front face has the Land type, including artifact lands and land creatures.
_Avoid_: Mana source (which also includes non-lands)

**Land MDFC**:
A modal double-faced **Card** with a spell on the front and a land on the back. It is counted as a spell and reported separately from **Lands**.
_Avoid_: Spell land, flip land

**Color Source**:
A **Land** counted once for each color it can produce. A fetch land counts for every color it can find in the **Deck** being analyzed.
_Avoid_: Producer

**Curve**:
How many spells a **Deck** has at each mana value. It counts the **Deck**'s **Commanders**, which are cast every game, and leaves out **Lands** and the **Sideboard**. A **Land MDFC** counts as a spell.
_Avoid_: Mana curve (when the count is meant), distribution

**Pip**:
A colored mana symbol in a spell's cost, measuring demand for that color. A hybrid **Pip** is split evenly between those of its colors the **Deck**'s **Lands** can produce. A Phyrexian **Pip** is not demand by default, because it can be paid with life.
_Avoid_: Mana symbol, devotion

**Game Changer**:
A **Card** on the official Commander list of cards that warp games. A **Game Changer** may also be classed as fast mana, which has its own limit.
_Avoid_: Staple, power card

**Minimum Bracket**:
The lowest official Commander Bracket whose card limits a **Deck** meets. Intent, speed, and combos can place the **Deck** higher, so it is a floor, not an estimate.
_Avoid_: Estimated bracket, tier, power level

**Salt Score**:
A measure of how much a **Deck** tends to annoy opponents: the sum of points for its **Cards** in salt categories such as land denial and locks. It is gomtg's own scale, not survey data.
_Avoid_: EDHREC salt, saltiness

**Power Score**:
A 0-10 measure of how efficiently a **Deck** is built, from its speed, consistency, interaction, and mana. It is comparable only between **Decks** of the same **Format**, and says nothing about combos or synergy.
_Avoid_: Power level, bracket, win rate

**Fast Mana**:
A **Card** that gives more mana than its cost allows early in the game: the fast-mana **Game Changers** plus a short list of others such as Sol Ring and Lotus Petal.
_Avoid_: Ramp (the broader **Role**)

**Complexity Score**:
A 0-10 measure of how much there is to read and keep track of when playing a **Deck**. It does not measure the skill the **Deck** demands, and it never affects the **Power Score**.
_Avoid_: Difficulty, skill

**Target Profile**:
A named set of recommended ranges for **Role** counts, **Lands**, and the mana curve, which a **Deck** is compared against. Some are built in for the Commander format; players define their own for anything else.
_Avoid_: Archetype, benchmark, template
