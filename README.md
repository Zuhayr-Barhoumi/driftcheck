# driftcheck

`driftcheck` is a small CLI for comparing two `.env`-style files and reporting configuration drift.

It detects:

- keys with different values
- keys that exist only in the first file
- keys that exist only in the second file

## Usage

```sh
go run ./cmd/driftcheck <file1> <file2>
```

Example:

```sh
go run ./cmd/driftcheck file1.env file2.env
```

Sample output:

```text
Difference for key 'DB_HOST': 'localhost' vs 'production.server.com'
Key 'API_KEY' exists in file1.env but not in file2.env
Key 'NEW_FEATURE' exists in file2.env but not in file1.env
```

If no drift is found, the command prints:

```text
No differences found.
```

## Exit Codes

- `0`: no differences found
- `1`: differences found
- `2`: invalid arguments or a file could not be read

## Supported File Format

`driftcheck` currently supports simple `.env` lines in this form:

```text
KEY=value
```

Blank lines and lines starting with `#` are ignored. Keys and values are trimmed for surrounding whitespace.

## Build

```sh
go build -o driftcheck ./cmd/driftcheck
```

Then run:

```sh
./driftcheck file1.env file2.env
```

## Development

```sh
go test ./...   # run the unit tests
go vet ./...    # static analysis
```

## Project Layout

```
cmd/driftcheck/   CLI entry point (args, exit codes, output)
internal/parser/  .env file reading and parsing
internal/diff/    config comparison logic
```
