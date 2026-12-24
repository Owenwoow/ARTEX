#!/usr/bin/env sh
# Audit upstream ARTEX updates for prompt, skill, report, or parser changes
# that may need follow-up in the Simplified Chinese overlay.
#
# Usage:
#   git fetch upstream
#   ./scripts/check-upstream-zh.sh [upstream/main] [HEAD]
set -eu

UPSTREAM_REF="${1:-upstream/main}"
BASE_REF="${2:-HEAD}"
RANGE="${BASE_REF}..${UPSTREAM_REF}"

COUNT="$(git rev-list --count "$RANGE")"
echo "=== Upstream commits in ${RANGE}: ${COUNT} ==="
if [ "$COUNT" = "0" ]; then
    echo "Already up to date with ${UPSTREAM_REF}."
    exit 0
fi

echo ""
echo "[1/5] Changed files in prompt / report / skill / sidequestion paths:"
git log "$RANGE" --stat -- \
    agent/prompt.go agent/promptcatalog.go agent/retester.go \
    agent/worker.go agent/planner.go agent/goals.go agent/mainagent.go \
    agent/chat.go agent/wrapup.go agent/compaction.go agent/dreamer.go \
    agent/debrief.go agent/untrusted_prompt.go \
    report/ skills/ sidequestion/ intercept/prompt.go intercept/closed_judge.go

echo ""
echo "[2/5] New explicit English language-lock directives in upstream diff:"
if git diff "$RANGE" -- agent/ server/ sidequestion/ skills/ | grep -En '^\+.*(Write in English|in English|English only|Reply.*English)'; then
    echo "-> Action: check agent/locale_zh.go applyLanguageOverride()."
else
    echo "None detected."
fi

echo ""
echo "[3/5] New BuiltinPromptSeeds / direct LLM Complete() calls:"
if git diff "$RANGE" -- agent/ server/ sidequestion/ | grep -En '^\+.*(BuiltinPromptSeeds|Provider\.Complete\(|DefaultTmpl[[:space:]]*=|DefaultPrompt[[:space:]]*=)'; then
    echo "-> Action: verify new agent roles or direct Complete() calls attach languageSystemBlock/suffix."
else
    echo "None detected."
fi

echo ""
echo "[4/5] Report template changes (check report/i18n_zh.go):"
git diff --stat "$RANGE" -- report/ || true

echo ""
echo "[5/5] Skills added/modified upstream:"
git diff --name-status "$RANGE" -- skills/ || true
