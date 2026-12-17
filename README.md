# TriviaGophers · A standup icebreaker in Go

I built TriviaGophers at Manulife to give a team a quick way to start standup together. Several teams used it. That made one detail especially important. When a host records a winner, whose leaderboard changes?

| Host | Team |
|---|---|
| ![Admin view for a trivia round](images/admin_portal.png) | ![The question page](images/question_page.png) |

The host opens `/admin/`, starts a question at `/trivia/` and selects the people who answered correctly. The next round can start with [the leaderboard](images/leaderboard.png). One host manages a round for the group, keeping the overhead for players low.

## Follow one point

The [handlers](main.go#L38-L84) expose a limitation of the archived build. The leaderboard reads a selected team, while `UpdateHandler` loads a fixed roster. A useful test would give two teams a player with the same name, award a point on one team and check both files.

The [offline tests](main_test.go) passed for rendering the admin template and interpreting a checkbox, including an empty selection. They leave team isolation, score persistence and live question retrieval untested.

<details>
<summary>Test the handlers and inspect a round</summary>

```sh
go test ./...
```

The tests use an in-memory HTTP recorder. For a manual round, run `go run .` in a disposable copy with fictional team files and inspect port 8080. [Question retrieval](api/trivia/trivia.go) can contact an external service. [Score storage](api/db/db.go) writes local files. The [templates](templates) define the pages.

</details>

[Screenshots and setup (archive)](https://github.com/thechenyuzhang/TriviaGophers/blob/be76c02558607fa55f65279d1bc7568233f8369f/README.md)
