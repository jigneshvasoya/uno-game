# DES-002: Screens

- **Status:** Approved by the project owner, 2026-12-15; Wild cancel changes approved 2026-12-16; password texts approved [2026-12-28](../../requirements/inbox/2026-12-28-admin-design-approval.md)
- **Requirements:** REQ-001 to REQ-009
- **Decisions:** [ADR-003](../decisions/ADR-003-react-client.md)

## Overview

Eight screens cover signing in, playing, and looking back at results. The images come from [`screens/mockups.html`](screens/mockups.html), which uses the reference card deck. Open that file in a browser to see the screens live. All names, scores and times are examples. The screens for waiting players, choosing a password and admins are in [DES-005](DES-005-accounts-and-approval.md#screens) and [DES-006](DES-006-admin-area-and-features.md#screens).

## Home

Anyone can see the ranking here. One form signs in and joins. If the name is new, the app asks "Create a new player called Maya?" first, so a typing mistake does not create one.

![Home screen](screens/home.png)

The line under the heading depends on the game:

| State | Text | Button |
|---|---|---|
| Nobody waiting | No game is running. Join now and wait for others. | Join the game |
| Players waiting | 3 players are waiting to start. | Join the game |
| Game in progress or paused | A game is in progress. You can join the next one. | Sign in |
| You are in the game | Your game is waiting for you. | Return to your game |

<img src="screens/home-phone.png" alt="Home screen on a phone" width="300">

## Waiting to start

Everyone sees who has joined. Only the first player sees **Start game**. Others see "Waiting for Maya to start".

![Waiting to start](screens/lobby.png)

## Table

Your cards are at the bottom, with opponents across the top in turn order.

![Table on a desktop](screens/table.png)

- The heading always says whose turn it is and, on your turn, what you can match.
- Playable cards sit higher. Other cards are lower and darker, and selecting one explains why it cannot be played.
- **Draw a card** works only on your turn. **Call UNO** works on your turn when you hold two cards, and afterward until someone catches you.
- A **Catch** button appears beside an opponent who missed their call.
- After a drawn card that can be played, the buttons become **Play it** and **Keep it**.
- After a Wild Draw 4, the player who must draw sees **Draw 4 cards** and **Challenge**. If they hold a Wild, it stays playable, and playing it cancels the Draw 4. When the Wild Draw 4 was someone's last card, there is no **Challenge**.
- If you challenge, you see the other player's cards and the outcome, such as "Maya had a red card, so Maya drew 4." Others see only the outcome. The cards stay until the next move.
- If a Wild is turned up to start, the first player sees **Choosing a color** before their turn, without **Cancel**.
- The border marks whose turn is next, or whose turn it is when it is not yours.

On a phone, 44 pixels of each card stay visible, enough to tap. Larger hands scroll sideways.

<img src="screens/table-phone.png" alt="Table on a phone" width="300">

## Choosing a color

Opens after a player selects a wild card. **Cancel** returns the card to the hand. For a Wild Draw 4, if you hold a card of the color in play, it also says "You have a red card, so this can be challenged."

![Choosing a color](screens/choose-color.png)

## Paused

Says who paused the game and who is missing. **Resume** appears only for the player who started the game, and works once everyone is back. They also see **End game**, which asks "End this game without a winner?" first.

![Game paused](screens/paused.png)

## Results

Opens when the game ends, and later from the history. The winner has both times; other players have a time to UNO only if they reached one card.

![Results](screens/results.png)

## Past games

Open to anyone. Games that ended without a winner are not listed.

![Past games](screens/history.png)

## Player

Open to anyone, from the ranking or a game.

![Player summary](screens/player.png)

## Messages

| Situation | Text |
|---|---|
| Wrong password | That name and password don't match. Try again. |
| Too many wrong passwords | Too many tries. Wait 15 minutes, then try again. |
| Game already started | This game has already started. You can join the next one. |
| Game full | This game already has 10 players. You can join the next one. |
| Connection lost | Reconnecting... Your seat is saved. |
| Creating a player | Create a new player called Maya? An admin must accept you before you can play. |
| Forgot password | Forgot your password? Ask an admin to reset it. |
| Removed while waiting | You were disconnected, so you lost your place. Join again. |
| Move out of date | The table changed. Check it and try again. |
| Player left during a game | Ben left, so the game is paused. |
| Ended early | Maya ended the game. There is no winner. |
| Ended by an admin | An admin ended the game. There is no winner. |
| Paused for 24 hours | This game was paused for 24 hours, so it ended without a winner. |

## Accessibility

- Every color is also shown by its shape and name.
- Everything works with a keyboard: arrow keys move through the hand and Enter plays a card.
- Turn changes and plays are announced to screen readers.
- Cards have text names, such as "Red 7".
- Movement is short, and removed when the device asks for reduced motion.

## Style

Colors come from the card deck: paper `#FBF6EA`, ink `#23243A`, table `#DCE3E1`. Headings and buttons use Fredoka SemiBold, served with the app under its open license. Other text uses the device's own font.

## Requirements coverage

| Requirement | Screen |
|---|---|
| REQ-001 | Home, Waiting to start |
| REQ-002 | Table, Choosing a color |
| REQ-003 | Past games, Results, Player |
| REQ-004 | Home |
| REQ-005 | Home |
| REQ-006 | Results, Player |
| REQ-007 | Paused |
| REQ-008 | Table, after reconnecting |
| REQ-009 | Table, Choosing a color, Results |

## Open questions

1. **What should the app be called?** The home screen uses a plain heading for now. UNO is Mattel's trademark, so choose another name before making it public.
