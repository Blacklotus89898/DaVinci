# One-shot setup of knowledge-service on a new Windows device (PowerShell 7+).
# Idempotent: safe to re-run after `git pull` to rebuild and re-register.
#
#   git clone https://github.com/Blacklotus89898/DaVinci.git; cd DaVinci
#   pwsh scripts/setup.ps1            # build, embeddings, smoke test, register with Claude Code
#   pwsh scripts/setup.ps1 -NoMcp     # skip the `claude mcp add` step
param([switch]$NoMcp)
$ErrorActionPreference = 'Stop'

$Repo = (Resolve-Path "$PSScriptRoot\..").Path
Set-Location $Repo

if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw 'Go 1.24+ is required (https://go.dev/dl/)' }
Write-Host "==> building ($((go version) -split ' ' | Select-Object -Index 2))"
New-Item -ItemType Directory -Force bin | Out-Null
$Version = (git describe --tags --always --dirty 2>$null); if (-not $Version) { $Version = 'dev' }
go build -ldflags="-s -w -X main.version=$Version" -o bin\knowledge-service.exe .\cmd\knowledge-service
go build -ldflags="-s -w -X main.version=$Version" -o bin\knowledge.exe .\cmd\knowledge

# Semantic search is optional: without Ollama the server falls back to TF-IDF.
$Provider = ''
if ((Get-Command ollama -ErrorAction SilentlyContinue) -and ($null -ne (ollama list 2>$null))) {
    Write-Host '==> ollama found — pulling nomic-embed-text (one-time, ~274 MB)'
    ollama pull nomic-embed-text 2>&1 | Out-Null
    $Provider = 'ollama'
} else {
    Write-Host '==> ollama not running — using TF-IDF keyword search (install Ollama later and re-run for semantic search)'
}

$Db = Join-Path $Repo 'knowledge.db'
$Docs = Join-Path $Repo 'docs'
$env:DB_PATH = $Db; $env:DOCS_PATH = $Docs; $env:EMBED_PROVIDER = $Provider
Write-Host "==> indexing $((Get-ChildItem $Docs -Recurse -Filter *.md).Count) docs"
.\bin\knowledge.exe ingest $Docs | Out-Null
Write-Host "==> smoke test: search 'disk pressure'"
.\bin\knowledge.exe search 'disk pressure' 2>$null | Select-Object -First 5

# Per-device settings live in knowledge.env next to bin/ (the binaries find it
# themselves), NOT in the MCP registration — re-registering can't drop them.
$EnvFile = Join-Path $Repo 'knowledge.env'
if (-not (Test-Path $EnvFile)) {
    $lines = @('# knowledge-service settings (see knowledge.env.example)', 'LOG_LEVEL=warn')
    if ($Provider) { $lines += 'EMBED_PROVIDER=ollama' }
    Set-Content -Path $EnvFile -Value $lines -Encoding utf8NoBOM
    Write-Host "==> wrote $EnvFile"
} else {
    Write-Host "==> keeping existing $EnvFile"
}

if (-not $NoMcp) {
    $Exe = Join-Path $Repo 'bin\knowledge-service.exe'
    if (Get-Command claude -ErrorAction SilentlyContinue) {
        Write-Host "==> registering MCP server 'knowledge' (user scope, no -e flags)"
        claude mcp remove knowledge -s user 2>$null | Out-Null
        claude mcp add knowledge $Exe --scope user
        claude mcp get knowledge | Select-String 'Status|Command'
    } else {
        Write-Host '==> Claude Code CLI not found — register later with:'
        Write-Host "    claude mcp add knowledge `"$Exe`" --scope user"
    }
}

if (-not $NoMcp) {
    $SkillDir = Join-Path $HOME '.claude/skills/map-repo'
    New-Item -ItemType Directory -Force $SkillDir | Out-Null
    $skill = (Get-Content -Raw skills/map-repo/SKILL.md).Replace('{{DAVINCI}}', ($Repo -replace '\\', '/'))
    [IO.File]::WriteAllText((Join-Path $SkillDir 'SKILL.md'), $skill)
    Write-Host "==> installed skill map-repo in $SkillDir"
}

Write-Host '==> done. Keep devices in sync with: pwsh scripts/kb-sync.ps1'
