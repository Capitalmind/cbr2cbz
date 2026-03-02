#!/usr/bin/env bash
# cbr2cbz.sh - Recursively convert CBR (RAR) files to CBZ (ZIP)
# Dependencies: unrar, zip, file, xxd or hexdump
# Usage: ./cbr2cbz.sh [directory]  (defaults to current directory)
#
# No set -e or set -u — errors are handled explicitly per iteration
# so a bad file never kills the loop.

TARGET_DIR="${1:-.}"
ERRORS=0
CONVERTED=0
SKIPPED=0

LOG_FILE="$HOME/Desktop/cbr2cbz_failures.log"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

# ─── Cleanup trap ─────────────────────────────────────────────────────────────
CURRENT_TMP=""
cleanup() {
    [[ -n "$CURRENT_TMP" && -d "$CURRENT_TMP" ]] && rm -rf "$CURRENT_TMP"
}
trap cleanup EXIT INT TERM

# ─── Dependency check ─────────────────────────────────────────────────────────
for cmd in unrar zip file; do
    if ! command -v "$cmd" &>/dev/null; then
        echo -e "${RED}Error: '$cmd' not installed. Aborting.${NC}"
        exit 1
    fi
done

# ─── Helpers ──────────────────────────────────────────────────────────────────
log_failure() {
    local file="$1" reason="$2"
    printf '[%s] FAILED: %s\n  Reason: %s\n\n' \
        "$(date '+%Y-%m-%d %H:%M:%S')" "$file" "$reason" >> "$LOG_FILE"
    echo -e "${RED}ERROR${NC} $reason"
    echo    "      $file"
}

IS_RAR5=0
validate_rar() {
    local f="$1"

    [[ ! -s "$f" ]] && { echo "Empty or missing file"; return 1; }

    # Read magic bytes to confirm RAR and detect version
    local magic
    magic=$(xxd -l 8 -p "$f" 2>/dev/null) \
        || magic=$(hexdump -n 8 -e '"%02x"' "$f" 2>/dev/null)

    case "$magic" in
        526172211a070000*) IS_RAR5=0 ;;  # RAR4
        526172211a070100*) IS_RAR5=1 ;;  # RAR5
        *)
            # Magic bytes unrecognised — fall back to file(1)
            if ! file "$f" | grep -qi "rar archive"; then
                echo "Not a valid RAR file (bad magic bytes)"; return 1
            fi
            ;;
    esac

    # Full CRC integrity test
    local tout
    tout=$(unrar t -inul "$f" 2>&1) || { echo "Integrity test failed: $tout"; return 1; }

    return 0
}

# ─── Init log ─────────────────────────────────────────────────────────────────
printf 'cbr2cbz run: %s\nSource: %s\n%s\n' \
    "$(date)" "$(cd "$TARGET_DIR" && pwd)" \
    "===========================================" > "$LOG_FILE"

echo "Scanning: $(cd "$TARGET_DIR" && pwd)"
echo "Failure log: $LOG_FILE"
echo "-------------------------------------------"

# ─── Main loop ────────────────────────────────────────────────────────────────
while IFS= read -r -d '' cbr_file; do

    base="${cbr_file%.*}"
    cbz_file="${base}.cbz"

    if [[ -f "$cbz_file" ]]; then
        echo -e "${YELLOW}SKIP${NC}  $(basename "$cbz_file") — already exists"
        ((SKIPPED++)) || true
        continue
    fi

    echo -e "${CYAN}----${NC}  $(basename "$cbr_file")"

    # ── Validate ──────────────────────────────────────────────────────────────
    FORCE_CONVERT=0
    val_err=$(validate_rar "$cbr_file" 2>&1)
    val_status=$?
    if [[ $val_status -ne 0 ]]; then
        echo -e "${YELLOW}WARN${NC}  Validation failed: $val_err"
        echo "      Attempting extraction anyway (best-effort)..."
        FORCE_CONVERT=1
    fi
    [[ $IS_RAR5 -eq 1 ]] && echo "      (RAR5 format)"

    # ── Extract — primary: flat ────────────────────────────────────────────────
    CURRENT_TMP=$(mktemp -d)
    extract_out=$(unrar e "$cbr_file" "$CURRENT_TMP/" 2>&1)
    extract_status=$?
    flat_count=$(find "$CURRENT_TMP" -maxdepth 1 -type f | wc -l)

    # ── Extract — fallback: preserve paths then flatten ───────────────────────
    # Use fallback if flat extraction hard-failed AND produced nothing.
    # For corrupt archives (FORCE_CONVERT), partial extraction is acceptable.
    if [[ $extract_status -ne 0 && $flat_count -eq 0 ]]; then
        echo "      Flat extraction produced no files, trying path-preserving fallback..."
        rm -rf "$CURRENT_TMP"
        CURRENT_TMP=$(mktemp -d)
        tmp_flat=$(mktemp -d)

        unrar x "$cbr_file" "$CURRENT_TMP/" 2>&1
        find "$CURRENT_TMP" -type f -exec mv -n {} "$tmp_flat/" \;
        fallback_count=$(find "$tmp_flat" -maxdepth 1 -type f | wc -l)

        if [[ $fallback_count -eq 0 ]]; then
            rm -rf "$tmp_flat"
            log_failure "$cbr_file" "Both extraction methods produced no files"
            rm -rf "$CURRENT_TMP"; CURRENT_TMP=""
            ((ERRORS++)) || true
            continue
        fi
        rm -rf "$CURRENT_TMP"
        CURRENT_TMP="$tmp_flat"
    fi

    # ── Guard: something was actually extracted ────────────────────────────────
    file_count=$(find "$CURRENT_TMP" -maxdepth 1 -type f | wc -l)
    if [[ $file_count -eq 0 ]]; then
        log_failure "$cbr_file" "Extraction produced no files"
        rm -rf "$CURRENT_TMP"; CURRENT_TMP=""
        ((ERRORS++)) || true
        continue
    fi
    echo "      Extracted $file_count file(s)"

    # ── Repack as CBZ (store, no recompression) ────────────────────────────────
    zip_out=$(cd "$CURRENT_TMP" && zip -0 -rq "$cbz_file" . 2>&1)
    zip_status=$?
    if [[ $zip_status -ne 0 ]]; then
        log_failure "$cbr_file" "ZIP creation failed: $zip_out"
        rm -f "$cbz_file"
        rm -rf "$CURRENT_TMP"; CURRENT_TMP=""
        ((ERRORS++)) || true
        continue
    fi

    # ── Verify CBZ integrity before touching the original ─────────────────────
    if ! zip -T "$cbz_file" &>/dev/null; then
        log_failure "$cbr_file" "CBZ failed integrity check — original preserved"
        rm -f "$cbz_file"
        rm -rf "$CURRENT_TMP"; CURRENT_TMP=""
        ((ERRORS++)) || true
        continue
    fi

    rm -rf "$CURRENT_TMP"; CURRENT_TMP=""

    # ── Only delete CBR after confirmed good CBZ ───────────────────────────────
    rm -f "$cbr_file"

    if [[ $FORCE_CONVERT -eq 1 ]]; then
        echo -e "${YELLOW}PARTIAL${NC} $(basename "$cbz_file") — converted with extraction warnings"
        printf '[%s] PARTIAL: %s\n\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$cbr_file" >> "$LOG_FILE"
    else
        echo -e "${GREEN}OK${NC}    $(basename "$cbz_file")"
    fi
    ((CONVERTED++)) || true

done < <(find "$TARGET_DIR" -type f -iname "*.cbr" -print0)

echo "-------------------------------------------"
echo "Done. Converted: $CONVERTED | Skipped: $SKIPPED | Errors: $ERRORS"
[[ $ERRORS -gt 0 ]] \
    && echo -e "${RED}Failures logged to: $LOG_FILE${NC}" \
    || echo "No errors."
