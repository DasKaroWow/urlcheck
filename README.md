# urlcheck

`urlcheck` is a small Go CLI tool that checks multiple URLs concurrently.

It can read URLs from command-line arguments or from a file, run HTTP checks in parallel using a worker pool, and print the result for each URL.

## Features

- Check multiple URLs concurrently
- Read input from:
  - positional arguments
  - a file with one URL per line
- Show:
  - request status (`OK` / `FAIL`)
  - HTTP status code
  - request duration
  - error message if the request failed
- Configurable number of workers
- Configurable per-request timeout

## Example

### Positional arguments

```bash
urlcheck https://example.com https://google.com
```

### File input

```bash
urlcheck --file urls.txt
```

Example `urls.txt`:

```text
https://example.com
https://google.com
https://httpbin.org/status/404
https://example.invalid
```

## Output example

```text
OK     200  199ms      https://example.com
OK     404  606ms      https://httpbin.org/status/404
FAIL   ---  5s         https://example.invalid | context deadline exceeded
```

## Flags

### `--file`

Read URLs from a file.

- One URL per line
- Empty lines are ignored
- Cannot be used together with positional URL arguments

### `--workers`, `-w`

Number of concurrent workers.

Default:

```text
10
```

### `--timeout`, `-t`

Timeout for a single request.

Default:

```text
5s
```

## Behavior

- HTTP `2xx`, `3xx`, `4xx`, and `5xx` responses are treated as successful checks, because a response was received
- Request failures such as timeout, DNS errors, TLS errors, or invalid URLs are shown as `FAIL`
- Results are printed in completion order, not in input order

## Implementation notes

This project is intentionally small and focused.

The first version was built mainly to practice:

- goroutines
- worker pools
- channels
- `sync.WaitGroup`
- `net/http`
- timeouts
- basic CLI input handling

## V2 ideas

Possible next improvements:

- preserve input order in output
- add JSON output
- support retries
- customize redirect behavior
- stop ongoing work on `Ctrl+C` with context cancellation
- improve error formatting
- add tests for timeout and file parsing

## Build

```bash
go build -o urlcheck .
```

## Run

```bash
./urlcheck --file urls.txt
```

## Status

Personal learning project.

## License

This project is licensed under the MIT License.
See the LICENSE file for details.
