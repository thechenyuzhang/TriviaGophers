# TriviaGophers • Standup trivia in Go

A host runs a question during standup and records winners. A team can return to the leaderboard to see scores across sessions.

## How it works

[The HTTP handlers](main.go) connect [question retrieval](api/trivia/trivia.go), [score storage](api/db/db.go) and [HTML templates](templates). Look at the [leaderboard](images/leaderboard.png) and [question screen](images/question_page.png) before running the service.

Run `go run .` in a disposable copy and inspect port 8080. Score updates write to local team files, with a hard-coded team in the update path. Trivia retrieval may reach an external service. Use fictional player data.

## Offline check

```sh
go test ./...
```

## Results and limits

The admin template rendered through an in-memory HTTP recorder. Checkbox handling passed for empty and nonempty input. The tests do not contact a trivia provider or mutate scores.

[Screenshots and setup at the original revision](https://github.com/thechenyuzhang/TriviaGophers/blob/be76c02558607fa55f65279d1bc7568233f8369f/README.md)
