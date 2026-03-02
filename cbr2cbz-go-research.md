# CBR2CBZ Go Binary — Research Findings

## Verdict: Go is viable, but hybrid approach needed

Pure Go handles ~95% of cases. The `unrar` binary is needed as fallback for corrupt archive partial recovery (the `-kb` flag). No pure-Go library can recover partial data from corrupt files.

---

## 1. Go RAR Libraries

### Primary: nwaples/rardecode/v2 (v2.2.2+)
- **Pure Go, BSD-2-Clause** — no CGO, no license issues
- Supports RAR 1.5, 2.0, 2.9 (RAR4), 5.0, and 7
- Solid archives: sequential access only (OpenReader + Next), no random Open()
- Multi-volume: supported via OpenReader
- Encrypted: supported, but RAR4 password detection is unreliable (may return ErrCorruptPPM instead of ErrBadPassword)
- **No partial data recovery** — corrupt file entry = error, no bytes returned
- **Must set MaxDictionarySize** to prevent OOM from crafted archives (CVE-2025-11579)
- Rich error types: ErrBadHeaderCRC, ErrCorruptBlockHeader, ErrBadFileChecksum, ErrUnexpectedArcEnd, ErrDecoderOutOfData, ErrCorruptPPM, ErrArchiveEncrypted, ErrBadPassword

### Wrapper: mholt/archives (successor to mholt/archiver v4)
- Thin wrapper around rardecode v2
- **ContinueOnError flag** — extracts what it can, logs per-file failures
- Unified interface across zip/tar/rar/7z
- Inherits all rardecode limitations

### Avoid: gen2brain/go-unarr
- CGO required, no RAR5 support, OOM bugs, broken CJK filenames — disqualified

### All roads lead to rardecode
Every Go library that handles RAR5 uses nwaples/rardecode under the hood.

---

## 2. RAR Format Edge Cases

### Corruption modes
| Mode | Impact | Recovery |
|------|--------|----------|
| CRC failure (single file, non-solid) | Other files extractable | unrar -kb keeps partial file |
| CRC failure (solid archive) | All files AFTER corrupt one lost | Only preceding files recoverable |
| Truncated archive | Missing end marker | Extract what exists |
| Corrupt headers | Parser skips to wrong offset, cascade failure | WinRAR repair or unrar only |
| Wrong magic bytes | Rejected entirely | Check if actually ZIP |

### .cbr files that are actually ZIPs — VERY COMMON
- ZIP magic: `50 4B 03 04` ("PK")
- RAR magic: `52 61 72 21` ("Rar!")
- Detection: read first 4 bytes. If ZIP, just rename to .cbz — no conversion needed.

### Solid archives
- WinRAR defaults to solid. Many CBR files are solid.
- One bad file = all subsequent files lost
- Must be read sequentially (no random access)

### Encrypted archives
- RAR4: AES-128. Password detection unreliable in Go.
- RAR5: AES-256 with PBKDF2. Reliable password detection.
- Two levels: file-data-only (headers readable) vs full encryption (nothing readable without password)

### Multipart/split archives
- Rare for CBR but possible if someone renamed one part
- Volume flag in main header (0x0001)

---

## 3. Filename & Encoding Issues

### Length limits
| Context | Limit |
|---------|-------|
| RAR4 path | ~2047 chars |
| RAR5 path | 2048 chars |
| Linux ext4 component | 255 bytes |
| Linux ext4 full path | 4096 bytes |
| CIFS/SMB component | 255 bytes (Linux VFS enforced) |
| ZIP filename field | 65535 bytes |

### Shift-JIS is extremely common in manga
- RAR4 on Japanese Windows = Shift-JIS filenames
- RAR5 stores UTF-8 natively
- Go's filepath package assumes UTF-8 — non-UTF-8 bytes pass through on Linux but break in ZIP writer
- Fix: use `golang.org/x/text/encoding/japanese` to transcode

### Special characters in filenames
- Brackets `[]` extremely common in comic naming: `[Author] Title v01.cbr`
- Go handles these fine (no shell expansion)
- Path separators: RAR5 mandates `/`, older archives may have `\` — normalize

### Duplicate filenames after flattening
- Nested dirs with `page001.jpg` in each chapter → collision when flattened
- Must detect and rename (e.g., append chapter prefix)

---

## 4. CBR/CBZ Content Issues

### Expected file types
- JPEG (vast majority), PNG, WebP, GIF, rarely BMP/TIFF

### Metadata to PRESERVE
- `ComicInfo.xml` — de facto standard (ComicRack/Kavita/Komga). Must stay at archive root.

### Junk to FILTER OUT
- `Thumbs.db`, `.DS_Store`, `desktop.ini`, `__MACOSX/`, `._*` files

### ZIP creation best practices
- **Store mode (no compression)** — images are already compressed, deflate wastes CPU for ~1% savings
- **Set UTF-8 flag** (General Purpose Bit 11) on all entries
- **ZIP64 only when needed** (>4GB or >65535 entries) for reader compatibility

---

## 5. Filesystem & NAS Edge Cases (Go-specific)

### CIFS/SMB mount pitfalls
- `os.Rename` fails across filesystems with EXDEV — **create temp files in same dir as output**
- `fs.WalkDir` can fail on CIFS with "no such file or directory" for `.` entry
- `Close()` on writable files can return EIO silently on network mounts — **always check Close() error**
- `os.WriteFile` is not atomic — use temp file + rename pattern

### Disk space
- Pre-check with `unix.Statfs` (point-in-time only)
- Handle `syscall.ENOSPC` during writes
- Decompression bomb defense: `io.LimitReader`, ratio monitoring

### Concurrency
- Worker pool via semaphore (bounded goroutines)
- Default `ulimit -n` is 1024 — close files eagerly
- Use `os.CreateTemp` for collision-free temp files

### Path traversal safety
- Go 1.24+: `os.Root` for traversal-resistant extraction
- Pre-1.24: `filepath.IsLocal` (Go 1.20+)
- Never follow symlinks during directory walk (`filepath.WalkDir` doesn't by default)

### Critical error constants
```
ENAMETOOLONG  — filename > 255 bytes
ENOSPC        — disk full
EXDEV         — cross-device rename
EMFILE        — too many open files
EIO           — network filesystem failure
```

---

## 6. Existing Tools — Gaps to Fill

### What exists
- **Dapbler/cbr2cbz (Python)**: Most complete — has --keep-broken, regex filtering, dry-run. Shells out to unrar.
- **gen2brain/cbconvert (Go)**: Feature-rich but requires CGO, focuses on image conversion not simple repacking.
- **simon987/cbr2cbz (C)**: Minimal. No error handling docs.
- **Komga (Kotlin)**: Auto-converts but no RAR5, no solid archives, rejected external binary dependency.

### What NO existing tool does well
- Graceful corrupt archive handling (only Dapbler's is experimental)
- Internal parallelism (all rely on external `parallel` or `xargs`)
- Per-file integrity verification before extraction
- ComicInfo.xml preservation
- Junk file filtering (Thumbs.db, .DS_Store, __MACOSX)
- ZIP-masquerading-as-CBR detection
- Proper structured error reporting

### unrar binary details
| Exit code | Meaning |
|-----------|---------|
| 0 | Success |
| 1 | Warning (non-fatal) |
| 2 | Fatal error |
| 3 | CRC error |
| 5 | Write error |
| 6 | Open error |
| 9 | Create error |
| 11 | Bad password |

Key flags: `-kb` (keep broken files), `-ierr` (errors to stderr), `-p-` (no password prompt)

---

## 7. Recommended Architecture

```
Input: .cbr file
  │
  ├─ Read magic bytes (4-8 bytes)
  │   ├─ ZIP magic? → rename to .cbz (done)
  │   ├─ RAR magic? → continue
  │   └─ Neither? → log error, skip
  │
  ├─ Try: rardecode v2 (pure Go, fast, in-process)
  │   ├─ Success → write CBZ (store mode, UTF-8 flag)
  │   ├─ Encrypted → log, skip (or prompt password)
  │   └─ Corrupt → fall through to unrar
  │
  ├─ Fallback: unrar binary with -kb flag
  │   ├─ Success/partial → write CBZ, mark as PARTIAL
  │   └─ Total failure → log error, skip
  │
  ├─ During extraction:
  │   ├─ Filter junk (Thumbs.db, .DS_Store, __MACOSX, ._*)
  │   ├─ Preserve ComicInfo.xml
  │   ├─ Sanitize filenames (length, encoding, path traversal)
  │   └─ Detect/resolve duplicate names after flattening
  │
  ├─ Write CBZ:
  │   ├─ Store mode (compression=0)
  │   ├─ UTF-8 flag on all entries
  │   ├─ ZIP64 only if needed
  │   └─ Temp file in same dir → atomic rename
  │
  ├─ Verify CBZ integrity
  ├─ Delete original .cbr only after verified
  └─ Log result (OK / PARTIAL / ERROR)

Parallelism: worker pool of N goroutines (default: NumCPU)
Temp files: same directory as output (avoids EXDEV)
NAS safety: check Close() errors, handle EIO
```

## 8. Licensing
- rardecode v2: BSD-2-Clause ✓
- mholt/archives: MIT ✓
- unrar binary: freeware (can read, cannot create RAR) ✓
- golang.org/x/text: BSD-3-Clause ✓
- No license conflicts for a personal tool
