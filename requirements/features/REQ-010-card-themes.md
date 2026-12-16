# REQ-010: Card themes

- **Status:** Draft
- **Priority:** Should
- **Source:** [Card themes ask](../inbox/2026-12-16-card-themes.md); card readability rules from the [reference deck](../../knowledge-base/card-deck/README.md)
- **Depends on:** REQ-001, REQ-002, REQ-007, REQ-008

## User story

As a player, I want each game to be played with one of several card themes, each with its own visual style, so that games look fresh and varied.

## Scope

**In:**

- A set of card themes, each with its own visual style for every card face and the card back.
- One theme set for the whole game when it starts, picked by the game and not by a player (how it is picked: open question 1).
- Keeping the game's theme for the rest of the game, through refresh, pause and resume, and showing it in the game's history.

**Out:**

- A player choosing a theme, or a saved per-player theme (the owner withdrew this, see the source).
- Changing the theme after the game has started.
- Themes for the table, page background or anything other than cards (open question 3).
- Any change to the deck, card IDs or rules. A theme changes only how a card looks.
- Artwork copied from another product or seller, the UNO logo or Mattel card art.

## Acceptance criteria

- **REQ-010-AC1:** Given a game that has not started, when the first player starts it, then one theme from the available set is picked for that game without any player choosing it.
- **REQ-010-AC2:** Given a started game, when any player looks at the cards, then every card they see (their hand, the discard pile, the draw pile and other players' face-down cards) shows in the game's theme, and every player sees the same theme.
- **REQ-010-AC3:** Given a started game, when a player refreshes the browser, returns after leaving, or the game is paused and resumed, then the cards still show in the same theme.
- **REQ-010-AC4:** Given a game in progress, when anyone tries to change its theme, then there is no way to do so and the theme stays the same until the game ends.
- **REQ-010-AC5:** Given a game that has not started, when players wait to start, then they see cards (if any are shown) in the default theme, which looks like the current reference deck.
- **REQ-010-AC6:** Given a finished game, when someone views it in the game history, then the name of the theme it was played with is shown.
- **REQ-010-AC7:** Given any theme, when a card is shown, then its color and value can be read from the visible left stripe in an overlapping hand, each color keeps its own shape (red diamond, yellow circle, green hexagon, blue square), 6 and 9 are underlined, and its alt text is the same as in the default theme.
- **REQ-010-AC8:** Given any theme, when a wild card's chosen color is shown, then the color can be told apart as easily as in the default theme.
- **REQ-010-AC9:** Given a theme is removed from the set, when an older game that used it is viewed in history or resumed, then it still shows correctly, in that theme or else in the default theme.

## Non-functional needs

- Accessibility: every theme keeps the reference deck's rule that color is never the only cue, and text and symbols keep enough contrast to read at hand size.
- All theme artwork is original to this project.

## Open questions

1. **How is the theme picked at the start?** Proposed: at random from the set, each theme equally likely. Other choices: each new game takes the next theme in a fixed order, or the owner sets one theme for all games.
2. **Which themes ship first?** The reference image could not be opened from here, so its style is not yet described. Proposed: the default theme plus two new ones in the spirit of the reference image, named once the owner confirms the style.
3. **Cards only, or the table too?** Proposed: cards only for now; a table theme can be a later requirement.
