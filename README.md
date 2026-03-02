# cbr2cbz

A fast, single-binary Go CLI tool that batch converts CBR (RAR) comic book archives to CBZ (ZIP) format.

## Why?

**RAR is proprietary.** Creating RAR files requires licensed software. ZIP is an open standard — every tool, reader, and OS handles it natively. CBZ is the better long-term format for comic archives.

**Reader compatibility.** Self-hosted comic servers like [Stump](https://www.stumpapp.dev/), Komga, and Kavita handle CBZ more reliably than CBR. RAR5 support is inconsistent — Komga doesn't support it at all. Some readers and file managers fail to generate thumbnails from RAR archives, particularly RAR5 format.

**RAR version fragmentation.** RAR4, RAR5, and RAR7 have different levels of support across systems and libraries. An archive created with WinRAR 7 may not extract on older systems. cbr2cbz handles RAR4, RAR5, and RAR7 transparently via [rardecode](https://github.com/nwaples/rardecode).

**Shell scripts break.** The typical `unrar` + `zip` bash approach silently fails on corrupt archives, doesn't handle filenames with special characters, ignores exit codes, can't process files in parallel, and doesn't recover partial data. cbr2cbz handles all of this.

## Features

- Pure Go RAR extraction (RAR4, RAR5, RAR7) — no external dependencies for normal archives
- `unrar` binary fallback with `-kb` flag for partial recovery of corrupt archives
- Parallel batch processing (default: one worker per CPU core)
- Detects `.cbr` files that are actually ZIPs and renames them instantly
- NAS/CIFS-safe writes (temp file + atomic rename, Close() error checking)
- Junk file filtering (Thumbs.db, .DS_Store, desktop.ini, \_\_MACOSX/)
- ComicInfo.xml preservation (kept as first entry in the CBZ)
- Shift-JIS/EUC-JP filename transcoding (common in manga archives)
- Path traversal prevention and filename sanitization
- Decompression bomb protection (per-file and per-archive size limits)
- ZIP Store mode — no re-compression of already-compressed images
- Structured failure log for PARTIAL and ERROR results
- Three result states: OK, PARTIAL (some files recovered), ERROR (unrecoverable)

## Installation

### Build from source

Requires Go 1.24+.

```bash
git clone https://github.com/Capitalmind/cbr2cbz.git
cd cbr2cbz
CGO_ENABLED=0 go build -o cbr2cbz ./cmd/cbr2cbz
```

This produces a single static binary with no runtime dependencies.

### Optional: unrar

The `unrar` binary is only needed as a fallback for corrupt archives where the pure Go extractor can't recover any files. For most comic collections, it's never used.

```bash
# Debian/Ubuntu
sudo apt install unrar

# Arch
sudo pacman -S unrar

# macOS
brew install unrar
```

## Usage

```
cbr2cbz [flags] <path>...
```

Each `<path>` can be a directory (recursively scanned for .cbr files) or a .cbr file directly.

### Examples

```bash
# Convert all .cbr files in a directory tree
cbr2cbz /mnt/nas/comics/

# Convert specific files
cbr2cbz manga_vol1.cbr manga_vol2.cbr

# Mix directories and files
cbr2cbz /mnt/nas/comics/ standalone.cbr

# Preview what would be converted
cbr2cbz --dry-run /mnt/nas/comics/

# Keep original .cbr files (even clean conversions)
cbr2cbz --keep /mnt/nas/comics/

# Process smallest files first with 4 workers
cbr2cbz --smallest-first -j 4 /mnt/nas/comics/

# Verbose output with custom failure log path
cbr2cbz -v --log /tmp/failures.log /mnt/nas/comics/
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-j`, `--workers N` | NumCPU | Number of parallel workers |
| `--dry-run` | false | Show what would be converted without doing it |
| `--keep` | false | Keep ALL original .cbr files after conversion |
| `--smallest-first` | false | Process smallest files first |
| `--log FILE` | `cbr2cbz_failures.log` | Failure log path |
| `-v`, `--verbose` | false | Verbose output |
| `--version` | | Print version and exit |

### Default Behavior

Original `.cbr` files are **deleted after a clean conversion** (OK result). Files with issues (PARTIAL or ERROR) are always kept. Use `--keep` to preserve all originals regardless of result.

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | All files converted successfully |
| 1 | Some files had errors (check failure log) |
| 2 | Invalid arguments |

## How It Works

```
.cbr file
  │
  ├─ Read magic bytes
  │   ├─ ZIP? → Rename to .cbz (done)
  │   ├─ RAR? → Continue
  │   └─ Unknown? → Error, skip
  │
  ├─ Extract with rardecode (pure Go)
  │   ├─ Success → Continue
  │   ├─ Partial → Keep extracted files, mark PARTIAL
  │   └─ 0 files + corruption error → Try unrar fallback
  │
  ├─ Sanitize filenames
  │   ├─ Transcode Shift-JIS/EUC-JP → UTF-8
  │   ├─ Flatten nested paths
  │   ├─ Filter junk files
  │   └─ Truncate, deduplicate
  │
  ├─ Write CBZ (ZIP store mode, atomic rename)
  │
  └─ Delete original .cbr (unless --keep)
```

## Designed For

- **[Stump](https://www.stumpapp.dev/)** — self-hosted comic/manga server
- **Komga** / **Kavita** — media servers that prefer CBZ
- **Any comic reader** — CBZ (ZIP) is universally supported
- **Large NAS collections** — parallel processing, NAS-safe writes, handles thousands of files

## License

MIT

## Tags

`stump` `comics` `manga` `ebooks` `cbr` `cbz` `rar` `zip` `converter` `comic-books`
