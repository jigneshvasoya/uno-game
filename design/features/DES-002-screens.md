# DES-002: Screens

- **Status:** Draft
- **Requirements:** none yet; assumes the scope in [DES-001](../architecture/DES-001-system-architecture.md#assumed-scope)
- **Decisions:** [ADR-003](../decisions/ADR-003-plain-web-client.md)

## Overview

Five screens take players from opening the site to the final score. The images come from `screens/mockups.html`, which uses the reference card deck. Text that depends on parked rules, such as scores, is only an example.

## Home

Create a room, or join one with a code. An invite link opens this screen with the code filled in.

![Home screen](screens/home.png)

## Lobby

Everyone sees who has joined. Only the host sees **Start game**, which needs at least two players. Others see "Waiting for Maya to start".

![Lobby](screens/lobby.png)

## Table

The player's own cards are at the bottom, with opponents across the top in turn order.

![Table on a desktop](screens/table.png)

- The heading always says whose turn it is and, on your turn, what you can match.
- Playable cards sit higher. Other cards are lower and darker, and selecting one explains why it cannot be played.
- **Draw a card** works only on your turn. **Call UNO** works only when you hold two cards and it is your turn.
- A **Catch** button appears beside an opponent who missed their call.
- After a drawn card that can be played, the buttons become **Play it** and **Keep it**.
- After a Wild Draw 4, the player who must draw sees **Draw 4 cards** and **Challenge**.
- The border marks whose turn is next, or whose turn it is when it is not yours.

On a phone, 44 pixels of each card stay visible, enough to tap. Larger hands scroll sideways.

<img src="screens/table-phone.png" alt="Table on a phone" width="300">

## Choosing a color

Opens after a player selects a wild card. **Cancel** returns the card to the hand.

![Choosing a color](screens/choose-color.png)

## Results

Shown after each round. Only the host sees **Next round**. When someone wins the game, the heading says so and the button becomes **Play again**.

![Round results](screens/results.png)

## Messages

| Situation | Text |
|---|---|
| Room not found | We can't find that room. Check the code and try again. |
| Game already started | This game has already started. Ask the host to invite you to the next one. |
| Room full | This room is full. |
| Connection lost | Reconnecting... Your seat is saved. |
| Room closed | This room has closed. Create a new one to keep playing. |

## Accessibility

- Every color is also shown by its shape and name.
- Everything works with a keyboard: arrow keys move through the hand and Enter plays a card.
- Turn changes and plays are announced to screen readers.
- Cards have text names, such as "Red 7".
- Movement is short, and removed when the device asks for reduced motion.

## Style

Colors come from the card deck: paper `#FBF6EA`, ink `#23243A`, table `#DCE3E1`. Headings and buttons use Fredoka SemiBold, served with the app under its open license. Other text uses the device's own font.

## Requirements coverage

Empty until requirements are approved.

| Criterion | How this design meets it |
|---|---|

## Open questions

1. **Should playable cards be highlighted for everyone?** Suggested: yes. It makes the game easier to learn, though some groups prefer to spot moves themselves.
2. **What should the app be called?** The home screen uses a plain heading for now. UNO is Mattel's trademark, so choose another name before making it public.
