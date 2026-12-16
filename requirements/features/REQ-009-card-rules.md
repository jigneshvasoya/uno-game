# REQ-009: Card rules

- **Status:** Approved by the project owner, 2026-12-15; AC29 to AC32 approved [2026-12-16](../inbox/2026-12-16-wild-cancel-approval.md)
- **Priority:** Must
- **Source:** [Mattel 42001pr](../../knowledge-base/notes/mattel-42001pr.md), chosen as the baseline in [approvals](../inbox/2026-12-15-approvals.md); open points settled in [this reply](../inbox/2026-12-15-card-rules-approval.md); cancelling a Wild Draw 4 from [this ask](../inbox/2026-12-16-wild-cancels-draw-four.md)
- **Depends on:** REQ-002

## User story

As a player, I want the game to follow the official rules, so that everyone knows what to expect.

## Scope

**In:** one round of the standard game, for 2 to 10 players.

**Out:** playing to 500 points, partners, tournaments, Challenge UNO, the lowest-total scoring variant, blank cards and house rules other than cancelling a Wild Draw 4 with a Wild (AC29 to AC32).

## Acceptance criteria

- **REQ-009-AC1:** Given a new game, when it starts, then the deck has the 108 cards listed in `deck.json`, every player has 7, and the rest form the draw pile.
- **REQ-009-AC2:** Given a turn, when a player plays a card that matches the current color, or the number or symbol of the top card, or is a Wild, then it is accepted.
- **REQ-009-AC3:** Given a turn, when a player draws, whether or not they could have played, then they get one card and may play only that card, if it can be played. Otherwise their turn ends.
- **REQ-009-AC4:** Given a Draw 2 is played, then the next player draws 2 cards and misses their turn.
- **REQ-009-AC5:** Given a Reverse is played with three or more players, then the direction of play changes.
- **REQ-009-AC6:** Given a Skip is played, then the next player misses their turn.
- **REQ-009-AC7:** Given a Wild is played, then the player chooses the color, which may be the current one.
- **REQ-009-AC8:** Given a Wild Draw 4 is played and accepted, then the player chooses the color, and the next player draws 4 cards and misses their turn.
- **REQ-009-AC9:** Given a Wild Draw 4 was played by someone holding a card of the color in play before it, when the next player challenges, then the player who played it draws 4 cards.
- **REQ-009-AC10:** Given a Wild Draw 4 was played by someone holding no card of that color, when the next player challenges, then the challenger draws 6 cards and misses their turn.
- **REQ-009-AC11:** Given a challenge, then only the challenger is shown the other player's hand, and only that player's.
- **REQ-009-AC12:** Given two players, when one plays a Reverse, Skip, Draw 2 or accepted Wild Draw 4, then the same player goes again.
- **REQ-009-AC13:** Given a player has one card left and has not called UNO, when another player catches them before the next player draws or plays, then they draw 4 cards.
- **REQ-009-AC14:** Given a player forgot to call UNO, when they call it before anyone catches them, then there is no penalty.
- **REQ-009-AC15:** Given a Draw 2 is turned up to start, then the first player draws 2 cards.
- **REQ-009-AC16:** Given a Reverse is turned up to start with three or more players, then the player to the dealer's right starts and play goes to the right.
- **REQ-009-AC17:** Given a Skip is turned up to start, then the player to the dealer's left is skipped.
- **REQ-009-AC18:** Given a Wild Draw 4 is turned up to start, then it goes back into the deck and another card is turned up.
- **REQ-009-AC19:** Given the draw pile is empty, when a card must be drawn, then the discard pile, except its top card, is shuffled to form a new draw pile.
- **REQ-009-AC20:** Given a player plays a Draw 2 or Wild Draw 4 as their last card, then the next player draws those cards before scoring.
- **REQ-009-AC21:** Given a game has ended, then the winner scores the cards left in all other hands: number cards at face value, Draw 2, Reverse and Skip 20 each, Wild and Wild Draw 4 50 each. Other players score 0.
- **REQ-009-AC22:** Given a Wild is turned up to start, then the first player chooses the color and then takes their turn.
- **REQ-009-AC23:** Given a Draw 2 is turned up to start, when the first player has drawn 2 cards, then they miss their turn.
- **REQ-009-AC24:** Given a Reverse is turned up to start with two players, then the dealer takes the first turn.
- **REQ-009-AC25:** Given a challenge to a Wild Draw 4 succeeds, then the chosen color stays and the challenger takes a normal turn.
- **REQ-009-AC26:** Given there are too few cards left to draw, when a player must draw, then they draw what is available and play moves on.
- **REQ-009-AC27:** Given a new game, when it starts, then the server picks the dealer at random.
- **REQ-009-AC28:** Given a player holds a card of the color in play, when they play a Wild Draw 4, then it is accepted, and the next player can challenge it.
- **REQ-009-AC29:** Given a Wild Draw 4 is waiting for the next player's answer, when that player plays a Wild instead of challenging or accepting, then nobody draws, that player chooses the color, and play moves on from them as after any Wild.
- **REQ-009-AC30:** Given a Wild Draw 4 is waiting for the next player's answer, when that player tries to answer it with a Wild Draw 4 or any card other than a Wild, then it is refused with a reason and the game does not change.
- **REQ-009-AC31:** Given a player plays a Wild Draw 4 as their last card, when the next player holds a Wild, then they may cancel it as in AC29 and draw nothing; otherwise they draw 4 before scoring, as in AC20. Nobody can challenge a Wild Draw 4 played as a last card.
- **REQ-009-AC32:** Given a player plays their second-to-last card without calling UNO and it is a Draw 2, when the skipped player draws the 2 cards, then the player can still be caught until the player after the skipped one draws or plays.

## Non-functional needs

The server applies every rule. The client never decides whether a move is legal.

## Decisions

The baseline sheet leaves these points open or contradicts itself. The project owner settled them in AC22 to AC27: a starting Wild, a starting Draw 2, a starting Reverse with two players, the turn after a successful challenge, running out of cards, and choosing the dealer.

The project owner added a house rule on 2026-12-16: a plain Wild cancels any Wild Draw 4 (AC29 to AC31). They also confirmed when the chance to catch a missed UNO call ends after a Draw 2 (AC32).

## Open questions

- none
