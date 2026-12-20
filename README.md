# dupl — Fast Duplicate File Finder

`dupl` is a simple Go CLI utility for recursively scanning a directory and identifying potential duplicate files based on filename and size.

## Features

- Recursively scans regular files under a directory (skips symlinks and logs unreadable subdirectories without aborting)
- Groups potential duplicates by filename + file size
- Prints deterministic, sorted output

## Usage

```sh
dupl -path /your/target/directory
dupl -p /your/target/directory
dupl /your/target/directory
```

If no path is provided, it scans the current directory (`.`).

### Command-Line Flags

| Flag | Description |
|---|---|
| `-path` | Root directory to scan (default: `.`) |
| `-p` | Alias for `-path` |
| `-v` | Show version and exit |
| `-h`, `-help` | Show help and exit |

## Build & Install

```sh
git clone https://github.com/raulviigipuu/dupl.git
cd dupl
go build -o dupl ./cmd/dupl
```

Or install to `GOBIN`:

```sh
go install ./cmd/dupl
```

## Testing

```sh
go test -v ./...
```

## Example Output

```text
INFO  2026/12/20 02:45:00 Searching for duplicate files in: /photos/archive
INFO  2026/12/20 02:45:00 Duplicates found (cat.jpg, 204800 bytes):
INFO  2026/12/20 02:45:00   /photos/archive/cat.jpg
INFO  2026/12/20 02:45:00   /photos/backup/cat.jpg
INFO  2026/12/20 02:45:00 Found 1 duplicate group(s).
```

> Note: Grouping by filename and size is fast, though files with identical names and sizes can occasionally have different contents.

## Project Structure

```text
dupl/
├── cmd/dupl/          # Main CLI entrypoint
│   └── main.go
├── internal/
│   ├── finder/        # Duplicate finding logic and tests
│   └── logx/          # Lightweight logging helper
├── go.mod
├── LICENSE
└── README.md
```

## License

MIT License — see [LICENSE](LICENSE) for details.
