# Keep a sparse clone of each repo's main with only its CallTree pages
# (docs/calltree/kb), and mount each one read-only through KB_MOUNTS as
# code-<name>. Repos come from code-maps.txt: one name=owner/repo per line.
# Other mounts (csus=…, code-local-* from the map-repo skill) are kept.
# Same behaviour as scripts/code-maps.sh (tested by scripts/code-maps_test.sh).
#
#   pwsh scripts/code-maps.ps1
$ErrorActionPreference = 'Stop'
$root = if ($env:CODE_MAPS_ROOT) { $env:CODE_MAPS_ROOT } else { (Resolve-Path "$PSScriptRoot\..").Path }
$base = if ($env:CODE_MAPS_URL) { $env:CODE_MAPS_URL } else { 'https://github.com/' }
$list = Join-Path $root 'code-maps.txt'
$envFile = Join-Path $root 'knowledge.env'
if (-not (Test-Path $list)) { Write-Host "code-maps: no $list (see code-maps.txt.example)"; exit 0 }
if (-not (Test-Path $envFile)) { Write-Host "code-maps: no $envFile — run scripts/setup.ps1 first"; exit 1 }

$changed = $false
$mounts = @()
foreach ($raw in Get-Content $list) {
    $line = ($raw -replace '#.*', '').Trim()
    if (-not $line) { continue }
    $name, $repo = $line -split '=', 2
    if ($name -notmatch '^[a-z0-9][a-z0-9-]*$') { Write-Host "code-maps: bad name '$name' (lowercase a-z 0-9 -), skipped"; continue }
    $dir = Join-Path $root "code-maps/$name"
    if (Test-Path (Join-Path $dir '.git')) {
        $before = git -C $dir rev-parse HEAD
        git -C $dir pull -q --ff-only
        if ($LASTEXITCODE -ne 0) { Write-Host "code-maps: ${name}: pull failed, kept the old copy" }
        if ((git -C $dir rev-parse HEAD) -ne $before) { $changed = $true }
    } else {
        New-Item -ItemType Directory -Force (Join-Path $root 'code-maps') | Out-Null
        git clone -q --depth 1 --filter=blob:none --sparse --branch main "$base$repo" $dir 2>$null
        if ($LASTEXITCODE -ne 0) {
            Write-Host "code-maps: ${name}: could not clone $base$repo, skipped"
            if (Test-Path $dir) { Remove-Item -Recurse -Force $dir }
            continue
        }
        git -C $dir sparse-checkout set --no-cone 'docs/calltree/kb/'
        $changed = $true
    }
    if (-not (Test-Path (Join-Path $dir 'docs/calltree/kb'))) { Write-Host "code-maps: ${name}: no docs/calltree/kb on main yet, skipped"; continue }
    $mounts += "code-$name=code-maps/$name/docs/calltree/kb"
}

$lines = @(Get-Content $envFile)
$old = ($lines | Where-Object { $_ -like 'KB_MOUNTS=*' } | Select-Object -Last 1)
$old = if ($old) { $old.Substring(10).Trim() } else { '' }
# Read the value as the loader does: one pair of surrounding quotes dropped.
if ($old.Length -ge 2 -and (($old[0] -eq '"' -and $old[-1] -eq '"') -or ($old[0] -eq "'" -and $old[-1] -eq "'"))) {
    $old = $old.Substring(1, $old.Length - 2)
}
$kept = @($old -split ';' | Where-Object { $_ -and (($_ -notlike 'code-*') -or ($_ -like 'code-local-*')) })
$new = (@($kept) + $mounts) -join ';'
# Same entries in another order (a hand edit) count as unchanged.
$sameSet = (@($new -split ';' | Where-Object { $_ } | Sort-Object) -join ';') -eq (@($old -split ';' | Where-Object { $_ } | Sort-Object) -join ';')
if (-not $sameSet) {
    if ($lines -like 'KB_MOUNTS=*') { $lines = $lines | ForEach-Object { if ($_ -like 'KB_MOUNTS=*') { "KB_MOUNTS=$new" } else { $_ } } }
    else { $lines += "KB_MOUNTS=$new" }
    [IO.File]::WriteAllText($envFile, (($lines -join "`n") + "`n"))
    $changed = $true
}
if ($changed) { Write-Host 'code-maps: updated — restart the session to re-index' } else { Write-Host 'code-maps: up to date' }
