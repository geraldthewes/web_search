#!/usr/bin/env bash
#
# install-skill.sh — Install the web-search agent skill.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/geraldthewes/web_search/main/install-skill.sh | bash
#
#   # Install into another agent's skills directory instead of the defaults:
#   curl -fsSL ... | SKILLS_DIR="$HOME/.hermes/skills" bash
#
# Defaults: ~/.agents/skills, plus ~/.claude/skills if ~/.claude exists.
#
set -euo pipefail

SKILL="web-search"
RAW="https://raw.githubusercontent.com/geraldthewes"
SKILL_URL="$RAW/web_search/main/skills/$SKILL/SKILL.md"

if [ -n "${SKILLS_DIR:-}" ]; then
    dirs=("$SKILLS_DIR")
else
    dirs=("$HOME/.agents/skills")
    if [ -d "$HOME/.claude" ]; then
        dirs+=("$HOME/.claude/skills")
    fi
fi

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
curl -fsSL "$SKILL_URL" -o "$tmp"

for dir in "${dirs[@]}"; do
    target="$dir/$SKILL"
    # A symlink points at a working copy; writing through it would overwrite that copy.
    if [ -L "$target" ]; then
        echo "Skipped $target (symlink)"
        continue
    fi
    mkdir -p "$target"
    install -m 644 "$tmp" "$target/SKILL.md"
    echo "Installed $target/SKILL.md"
done

# --- commands the skill uses ------------------------------------------------

if ! command -v web_search >/dev/null 2>&1; then
    echo "warning: web_search is not on PATH. Install it with:" >&2
    echo "  curl -fsSL $RAW/web_search/main/install.sh | bash" >&2
fi
if ! command -v web_fetch >/dev/null 2>&1; then
    echo "warning: web_fetch is not on PATH. Install it with:" >&2
    echo "  curl -fsSL $RAW/readerlm-litserve/main/tools/web_fetch/install.sh | bash" >&2
fi
