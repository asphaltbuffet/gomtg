# Roles

A Role is a job a card does in a deck. `gomtg roles` counts how many cards fill each of seven Roles, so you can see at a glance whether a deck has enough ramp, draw, and removal. This page says what each Role means and how a card gets one.

A card can fill several Roles. Pentarch Ward draws a card and gives protection, so it is both Card Draw and Protection. The counts can therefore add up to more than the deck.

## How a card gets a Role

`gomtg` reads each card's rules text, type line, and the mana it can produce, and matches them against a fixed set of patterns. It ignores reminder text (the text in parentheses, such as the explanation after `Cycling {2}`), and it ignores the card's own name. The same card has the same Roles in every deck.

If your decklist is an Archidekt export and a card has a category that names a Role, such as `[Removal]`, the card also has that Role. A category only adds a Role. It never takes one away, because Archidekt fills in categories by default and they are not always right. The names that count, in any case:

| Role | Category names |
|---|---|
| Ramp | `Ramp` |
| Card Draw | `Card Draw`, `Draw` |
| Spot Removal | `Spot Removal`, `Removal` |
| Counterspell | `Counterspell`, `Counterspells` |
| Board Wipe | `Board Wipe`, `Sweeper`, `Wipe` |
| Tutor | `Tutor`, `Tutors` |
| Protection | `Protection` |

Other categories, such as `Anthem` or `Land`, are ignored.

## The Roles

### Ramp

Cards that give you more mana than the land drop alone.

- Counts: a permanent that is not a land and makes mana, such as Sol Ring, Arcane Signet, or Llanowar Elves; a spell that adds mana, such as Dark Ritual; a spell that searches for lands and puts them onto the battlefield, such as Cultivate or Farseek; effects that put a land from your hand onto the battlefield or let you play an additional land.
- Does not count: lands, even ones that tap for mana. A Forest has no Role, and neither does a fetch land such as Evolving Wilds. A search that only puts a land into your hand has no Role.
- Not yours: Path to Exile lets the *other* player search for a land, so it is not Ramp.

### Card Draw

Cards that put more cards in your hand.

- Counts: "draw a card", "draw two cards", and the like, on any card, including a creature that draws when it enters; each-player draws such as Wheel of Fortune; effects that exile cards from the top of your library for you to play; effects that look at or reveal the top of your library and put cards into your hand, such as Fact or Fiction.
- Does not count: a trigger that waits for a draw, such as Sheoldred, the Apocalypse, or a replacement such as Laboratory Maniac; cards that only make an opponent draw; cycling, which is only reminder text; returning cards from the graveyard, such as Eternal Witness.

### Spot Removal

Cards that deal with one permanent.

- Counts: destroy or exile a target creature, permanent, artifact, enchantment, or planeswalker (Swords to Plowshares, Vindicate); damage to a target creature, planeswalker, or any target (Lightning Bolt); damage divided among targets (Fire // Ice); a -X/-X on a target creature; a target player or opponent sacrificing a creature (Diabolic Edict); putting a target on top of or into its owner's library (Excommunicate, Chaos Warp).
- Does not count: your own permanents (a flicker such as Ephemerate), and cards in a graveyard (Deathrite Shaman); bouncing a card to its owner's hand, which is tempo and not removal; a combat trick such as -2/-0; anything that hits all or each creature, which is a Board Wipe.

### Counterspell

Cards that counter a spell or an ability: Counterspell, Mana Leak, Force of Will. Putting a +1/+1 counter on a creature is not a Counterspell.

### Board Wipe

Cards that destroy or exile all of a kind: all creatures, permanents, artifacts, or enchantments (Wrath of God, Toxic Deluge), or that deal damage to or give a -X/-X to every creature (Anger of the Gods, Pyroclasm). A Board Wipe is not also Spot Removal.

### Tutor

Cards that search your library for a card other than a land: Demonic Tutor, Worldly Tutor, Birthing Pod. A search for lands only is Ramp when the lands go onto the battlefield, and nothing when the card does something else.

### Protection

Cards that keep you or your permanents from being removed or targeted: giving hexproof, shroud, indestructible, or protection from something to a permanent (Heroic Intervention, Swiftfoot Boots, Lightning Greaves), preventing damage that would be dealt to your permanents, regenerating, and phasing out.

A card that only gives itself protection, hexproof, or indestructible is not Protection, whether it is a keyword (Silver Knight has protection from red) or an ability (Adanto Vanguard can pay life to become indestructible). Neither gets a Role for that.

## What is left without a Role

Spells that fit none of the Roles are listed under "No Role". These are usually creatures and anthems whose job is to win the game, not to fill one of the seven jobs. Lands with no Role are only counted ("24 Lands with no Role"), and not listed.

## Limits

The Roles come from patterns, so a card can be missed or put in a Role you would not choose. Cards with unusual wording are the likeliest to be missed: Windfall draws "cards equal to" a number, and it is not counted. If a card is wrong, [open an issue](https://github.com/asphaltbuffet/gomtg/issues) with its name, or add a category to the card in your deck builder to give it the Role you want.

## Example

This is a white weenie deck exported from Archidekt. The seven Protection cards are mostly there because Archidekt filed them under `[Protection]`, which adds the Role. Without the categories, only Pentarch Ward would be Protection.

```console
$ gomtg roles xwhite.txt
Role          Cards
Ramp              1  Knight of the White Orchid ×1
Card Draw         2  Pentarch Ward ×2
Spot Removal      5  Excommunicate ×3, Path to Exile ×1, Reciprocate ×1
Counterspell      0
Board Wipe        0
Tutor             0
Protection        7  Blinding Angel ×1, Knight-Captain of Eos ×1, Palace Guard ×1, Pentarch Ward ×2, Silver Knight ×1, White Knight ×1

A Card can fill several Roles, so these counts can add up to more than the Deck.
No Role (23): Children of Korlis ×4, Errant Doomsayers ×4, Glorious Anthem ×1, ...
24 Lands with no Role
```

See [usage](usage.md#do-i-have-enough-ramp-draw-and-removal) for how to run the command and read its output, and [the API reference](api.md#gomtg-roles) for its JSON.
