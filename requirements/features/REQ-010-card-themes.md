# REQ-010: Card themes

- **Status:** Draft
- **Priority:** Should
- **Source:** [Card themes ask](../inbox/2026-12-16-card-themes.md); card readability rules from the [reference deck](../../knowledge-base/card-deck/README.md)
- **Depends on:** REQ-001, REQ-002, REQ-003, REQ-004, REQ-007, REQ-008

## User story

As the player who starts a game, I want to choose the card theme for that game, each theme with its own visual style, so that our table looks the way we like; and I want my choice remembered for the next game I start.

## Scope

**In:**

- A set of card themes, each with its own visual style for every card face and the card back.
- The player who can start the game (REQ-001-AC6 and AC11) choosing the game's theme before it starts, and that same player changing it at any time, including during the game.
- One theme for the whole table: every player sees the same one.
- Saving the theme with the game, so it holds through refresh, pause and resume, and shows in the game's history.
- Remembering the starter's last choice and offering it first the next time they start a game.

**Out:**

- Other players choosing or changing the theme.
- Themes for the table, page background or anything other than cards (open question 3).
- Any change to the deck, card IDs or rules. A theme changes only how a card looks.
- Artwork copied from another product or seller, the UNO logo or Mattel card art.

## Acceptance criteria

- **REQ-010-AC1:** Given a game that has not started, when the player who can start it opens the theme choice, then they see every available theme by name with a preview of its cards, and the selected one is marked.
- **REQ-010-AC2:** Given a game that has not started, when the player who can start it picks a theme, then every waiting player sees the new theme's name without refreshing, and the starter can change it again any number of times before starting.
- **REQ-010-AC3:** Given a game that has not started, when any other player tries to choose or change the theme, then they have no way to do so.
- **REQ-010-AC4:** Given a starter who has never chosen a theme, when the game waits to start, then the default theme, which looks like the current reference deck, is selected.
- **REQ-010-AC5:** Given a player chose a theme for a game they started, when they are next the player who can start a game, then that theme is selected at first, and they can change it.
- **REQ-010-AC6:** Given a started game, when any player looks at the cards, then every card they see (their hand, the discard pile, the draw pile and other players' face-down cards) shows in the game's theme, and every player sees the same theme.
- **REQ-010-AC7:** Given a started game, when a player refreshes the browser, returns after leaving, or the game is paused and resumed, then the cards still show in the same theme.
- **REQ-010-AC8:** Given a game in progress, when the player who started it picks another theme, then every player's cards switch to the new theme without refreshing, and the game state, turn, hands and timers are unchanged.
- **REQ-010-AC13:** Given a game in progress, when any player other than the one who started it tries to change the theme, then they have no way to do so.
- **REQ-010-AC14:** Given the theme changed during a game, when a player refreshes or the game is resumed, then the cards show in the latest theme, and the game history shows that latest theme.
- **REQ-010-AC9:** Given a finished game, when someone views it in the game history, then the name of the theme it was played with is shown.
- **REQ-010-AC10:** Given any theme, when a card is shown, then its color and value can be read from the visible left stripe in an overlapping hand, each color keeps its own shape (red diamond, yellow circle, green hexagon, blue square), 6 and 9 are underlined, and its alt text is the same as in the default theme.
- **REQ-010-AC11:** Given any theme, when a wild card's chosen color is shown, then the color can be told apart as easily as in the default theme.
- **REQ-010-AC12:** Given a theme is removed from the set, when an older game that used it is viewed in history or resumed, or a starter's remembered choice is that theme, then the default theme is used in its place.

## Non-functional needs

- Accessibility: every theme keeps the reference deck's rule that color is never the only cue, and text and symbols keep enough contrast to read at hand size.
- All theme artwork is original to this project.

## Open questions

1. **Who changes the theme if the player who started the game leaves it?** Proposed: nobody; the theme stays as it is.
2. **Which themes ship first?** The reference image could not be opened from here, so its style is not yet described. Proposed: the default theme plus two new ones in the spirit of the reference image, named once the owner confirms the style.
3. **Cards only, or the table too?** Proposed: cards only for now; a table theme can be a later requirement.
