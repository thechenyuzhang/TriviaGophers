# TriviaGophers · Standup trivia in Go

A host runs a question during standup and records winners. A team can return to the leaderboard to see scores across sessions.

I built TriviaGophers at Manulife as a short social activity for an existing team ritual. The host needs to get from a question to a recorded result quickly enough that the game can fit into standup.

## One round from two perspectives

| Host | Team |
|---|---|
| ![Admin view for a trivia round](images/admin_portal.png) | ![The question page](images/question_page.png) |

Imagine a standup with three players. Two solve the question. The host selects both names and submits the result. The interesting case is the next day, when nobody gets the question right. An empty selection should be distinguishable from the previous winners.

Follow the [question screen](images/question_page.png) to the [leaderboard](images/leaderboard.png). In the server, `/admin/` presents the management view, `/trivia/` serves the question and `/update` receives a score change.

## Implementation

[The HTTP handlers](main.go) connect [question retrieval](api/trivia/trivia.go), [score storage](api/db/db.go) and [HTML templates](templates). Look at the [leaderboard](images/leaderboard.png) and [question screen](images/question_page.png) before running the service.

Run `go run .` in a disposable copy and inspect port 8080. Score updates write to local team files, with a hard-coded team in the update path. Trivia retrieval may reach an external service. Use fictional player data.

## Local check

```sh
go test ./...
```

## Verification and limits

The admin template rendered through an in-memory HTTP recorder. Checkbox handling passed for empty and nonempty input. The tests do not contact a trivia provider or mutate scores.

## What to test next

The team selection and update paths need to agree about which team owns a score. A good integration test would create two fictional teams with the same player name, award a point to one team and read both leaderboards. Use disposable files because this exercises persistence.

[Screenshots and setup (archive)](https://github.com/thechenyuzhang/TriviaGophers/blob/be76c02558607fa55f65279d1bc7568233f8369f/README.md)
