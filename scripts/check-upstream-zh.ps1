<#
.SYNOPSIS
  Audit upstream ARTEX updates for prompt, skill, report, or parser changes
  that may need follow-up in the Simplified Chinese overlay.

.EXAMPLE
  git fetch upstream
  .\scripts\check-upstream-zh.ps1
  .\scripts\check-upstream-zh.ps1 -UpstreamRef upstream/main
#>
param(
    [string]$UpstreamRef = "upstream/main",
    [string]$BaseRef = "HEAD"
)

$ErrorActionPreference = "Stop"

$range = "$BaseRef..$UpstreamRef"
$commitCount = (git rev-list --count $range).Trim()
Write-Host "=== Upstream commits in $range : $commitCount ===" -ForegroundColor Cyan
if ($commitCount -eq "0") {
    Write-Host "Already up to date with $UpstreamRef." -ForegroundColor Green
    exit 0
}

Write-Host "`n[1/5] Changed files in prompt / report / skill / sidequestion paths:" -ForegroundColor Yellow
$watchPaths = @(
    "agent/prompt.go",
    "agent/promptcatalog.go",
    "agent/retester.go",
    "agent/worker.go",
    "agent/planner.go",
    "agent/goals.go",
    "agent/mainagent.go",
    "agent/chat.go",
    "agent/wrapup.go",
    "agent/compaction.go",
    "agent/dreamer.go",
    "agent/debrief.go",
    "agent/untrusted_prompt.go",
    "report/",
    "skills/",
    "sidequestion/",
    "intercept/prompt.go",
    "intercept/closed_judge.go"
)
git log $range --stat -- @watchPaths

Write-Host "`n[2/5] New explicit English language-lock directives in upstream diff:" -ForegroundColor Yellow
$enLocks = git diff $range -- agent/ server/ sidequestion/ skills/ | Select-String -Pattern '^\+.*(Write in English|in English|English only|Reply.*English)'
if ($enLocks) {
    $enLocks | ForEach-Object { Write-Host $_.Line -ForegroundColor Red }
    Write-Host "-> Action: check agent/locale_zh.go applyLanguageOverride()." -ForegroundColor Red
} else {
    Write-Host "None detected." -ForegroundColor Green
}

Write-Host "`n[3/5] New BuiltinPromptSeeds / direct LLM Complete() calls:" -ForegroundColor Yellow
$newCalls = git diff $range -- agent/ server/ sidequestion/ | Select-String -Pattern '^\+.*(BuiltinPromptSeeds|Provider\.Complete\(|DefaultTmpl\s*=|DefaultPrompt\s*=)'
if ($newCalls) {
    $newCalls | ForEach-Object { Write-Host $_.Line -ForegroundColor Magenta }
    Write-Host "-> Action: verify new agent roles or direct Complete() calls attach languageSystemBlock/suffix." -ForegroundColor Magenta
} else {
    Write-Host "None detected." -ForegroundColor Green
}

Write-Host "`n[4/5] Report template changes (check report/i18n_zh.go):" -ForegroundColor Yellow
$repDiff = git diff --stat $range -- report/
if ($repDiff) {
    $repDiff
} else {
    Write-Host "No changes in report/." -ForegroundColor Green
}

Write-Host "`n[5/5] Skills added/modified upstream:" -ForegroundColor Yellow
$skillDiff = git diff --name-status $range -- skills/
if ($skillDiff) {
    $skillDiff
} else {
    Write-Host "No changes in skills/." -ForegroundColor Green
}
