# Release Brake

Flag routes with a large latency regression after a canary release.

**Go 1.22+** · Standard library · Comparison by route

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a noisy fast route and a slow checkout. To try your own data, send one JSON object to standard input.

```json
{"baseline":{"api":1,"checkout":200},"canary":{"api":3,"checkout":300},"allowance":10,"percent":25}
```

The result is written to standard output.

```json
["checkout"]
```

## How it works

Supply matching maps of measured latencies in milliseconds. A route must exceed both the absolute and relative allowance before it is flagged. Ratios use the baseline for that route. A missing or nonpositive baseline prevents a misleading comparison.

Read [the implementation](regressions.go) and [the test cases](regressions_test.go) together. The tests also cover an improvement and a missing route. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Compare repeated measurements and require a minimum sample size.
