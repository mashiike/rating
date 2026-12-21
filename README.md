# rating

[![Go Reference](https://pkg.go.dev/badge/github.com/mashiike/rating.svg)](https://pkg.go.dev/github.com/mashiike/rating)
[![Test](https://github.com/mashiike/rating/actions/workflows/test.yaml/badge.svg)](https://github.com/mashiike/rating/actions/workflows/test.yaml)

A dependency-free Go implementation of [Glicko-2](https://www.glicko.net/glicko/glicko2.pdf), following Mark E. Glickman's March 2022 specification. Ratings contain a strength, rating deviation (RD), and volatility. The core is independent of storage, clocks and matchmaking.

## Install

Requires Go 1.26 or later.

```sh
go get github.com/mashiike/rating
```

## Update a rating period

```go
package main

import (
    "fmt"
    "log"

    "github.com/mashiike/rating"
)

func main() {
    player := rating.New(1500, 200, rating.InitialVolatility)
    opponents := []rating.Rating{
        rating.New(1400, 30, 0.06),
        rating.New(1550, 100, 0.06),
        rating.New(1700, 300, 0.06),
    }
    scores := []float64{rating.ScoreWin, rating.ScoreLose, rating.ScoreLose}
    updated, err := player.Update(opponents, scores, rating.DefaultTau)
    if err != nil {
        log.Fatal(err)
    }
    r, rd, sigma := updated.Values()
    fmt.Printf("%.2f %.2f %.6f\n", r, rd, sigma)
}
```

The worked example yields approximately 1464.06, 151.52, and 0.059996. Use `rating.Default(rating.InitialVolatility)` for a new competitor (1500, 350, 0.06).

Use each competitor's **start-of-period** rating for all games in that period. Calculate all players' new ratings before replacing the previous values. Scores are 1 for a win, 0.5 for a draw, and 0 for a loss; fractional scores in [0,1] are also accepted. Tau controls volatility changes (commonly 0.3–1.2).

An inactive period is `player.Update(nil, nil, tau)`: strength and volatility stay unchanged and RD increases. There is no RD cap in the standard formula. Applications may impose their own policy.

## Incremental collection

```go
estimate := rating.NewEstimated(player)
for i, opponent := range opponents {
    if err := estimate.ApplyMatch(opponent, scores[i]); err != nil {
        return err
    }
}
preview := estimate.Rating() // provisional; no new volatility calculation
_ = preview
if err := estimate.Fix(rating.DefaultTau); err != nil {
    return err
}
updated := estimate.Fixed
_ = updated
```

Here the snippet belongs inside a function returning an error. `Fix` finalizes the current period and resets the accumulated statistics, allowing reuse for the next period. `Rating` returns the fixed rating when no games are pending. Methods synchronize access to the estimate; do not copy an estimate after use or access/mutate its exported fields concurrently. Persist a consistent snapshot under the estimate's lock.

## Precision and persistence

- `Values` exposes full floating-point precision. Legacy `Strength`, `Deviation`, `Volatility` and formatting retain their display truncation.
- Binary encoding retains the existing version-1 layout and full internal precision. JSON and text retain their existing human-readable, lossy format.
- `New` preserves its historical non-error-returning signature; use `Validate` to check a player's rating. Updates reject invalid inputs and numerical failures without changing the fixed rating.
- `WinProb` is the existing symmetric heuristic with both RDs, not the opponent-only expected score used by the Glicko-2 update.

## Teams and matchmaking

The existing `ratingutil` package provides optional player/team and round-robin helpers; team aggregation is a heuristic, not part of the original Glicko-2 specification. Its built-in players/teams use fixed snapshots when applying matches. The utility is not a transactional or concurrent match store; custom elements and strategies manage their own state. Keep matchmaking, asymmetric roles, persistence, and scheduling policies outside the core.

## Development

```sh
go test ./...
go test -race ./...
go vet ./...
go test -run '^$' -fuzz FuzzUpdate -fuzztime 10s .
```

English API documentation is maintained here; Japanese issue reports and contributions are welcome.

MIT license.
