param(
    [string]$Commit,
    [string]$Since,
    [switch]$ListOnly,
    [switch]$Apply,
    [string]$UpstreamUrl = "https://github.com/luyuan-cpp/xuanming-server-mmo.git"
)

$ErrorActionPreference = "Stop"

$remotes = git remote
if ($remotes -notcontains "upstream") {
    Write-Host "Adding upstream remote -> $UpstreamUrl"
    git remote add upstream $UpstreamUrl
}

if ($Commit) {
    Write-Host "Fetching upstream commit $Commit (depth=2)..."
    git fetch --depth=2 upstream $Commit
    git show --stat --oneline $Commit
    if (-not $ListOnly) {
        git cherry-pick -x $Commit
        Write-Host "Cherry-picked $Commit. Update .upstream-base-sha if advancing baseline."
    }
    exit 0
}

if ($Since) {
    $baseSha = (Get-Content .upstream-base-sha -Raw).Trim()
    Write-Host "Fetching upstream main since $Since (current base: $baseSha)..."
    git fetch --shallow-since="$Since" upstream main
    $range = "$baseSha..upstream/main"
    git log --reverse --oneline $range
    if ($Apply) {
        git cherry-pick -x $range
        $newHead = (git rev-parse upstream/main).Trim()
        Set-Content -Path .upstream-base-sha -Value $newHead -NoNewline
        Write-Host "Updated .upstream-base-sha -> $newHead"
    }
    exit 0
}

Write-Host "Usage:"
Write-Host "  .\tools\sync_upstream_bugfix.ps1 -Commit <upstream_sha>"
Write-Host "  .\tools\sync_upstream_bugfix.ps1 -Since '2026-12-01T00:00:00Z' -ListOnly"
Write-Host "  .\tools\sync_upstream_bugfix.ps1 -Since '2026-12-01T00:00:00Z' -Apply"
