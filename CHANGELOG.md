# Changelog

## Unreleased

### Fixed
- Correct the Glicko-2 volatility objective and bound the Illinois solver, returning errors on numerical failure.
- Reset accumulated match statistics after finalizing a period; reject non-finite scores, invalid rating parameters and tau without changing the estimate.
- Use stable logistic tails and avoid overflow in deviation calculations.
- Accept signed strengths and explicit zero RD in text parsing; preserve the receiver on failed text/JSON decoding.
- Use period-start snapshots for built-in ratingutil players and teams; finalize periods at the exact boundary and reject nonpositive durations.

### Added
- Full-precision `Rating.Values`, `Rating.Validate`, conventional `InitialVolatility`, `DefaultTau`, and correctly spelled `IsWeaker` (the original method remains available).
- Official worked-example, regression, fuzz and utility tests; modern CI and English documentation.

### Changed
- Go 1.26 minimum; removed the external errors dependency.
- Standard Glicko-2 no longer caps RD at 350. Inactive periods increase RD even beyond the initial deviation. Applications wanting the old cap should apply their own policy.
- A provisional estimate with no pending games returns its fixed rating rather than aging it prematurely.
- Existing serialized formats and legacy accessor truncation remain unchanged. Finalized values may differ from historical versions because of the formula correction.
- Custom team/multiplayer heuristics remain optional; asymmetric ratings and matchmaking remain out of scope for the core.
