param(
    [string]$Variant = "all",
    [string]$OutDir = "dist"
)

$ErrorActionPreference = "Stop"
$ProjectDir = $PSScriptRoot
if (-not [System.IO.Path]::IsPathRooted($OutDir)) {
    $OutDir = Join-Path $ProjectDir $OutDir
}

# 从 cmd/mhub/device_*.go 的 //go:build 提取变体标签 (如 logi)
$variants = [ordered]@{ core = "" }
Get-ChildItem -LiteralPath (Join-Path $ProjectDir "cmd\mhub") -Filter "device_*.go" | ForEach-Object {
    $line = Select-String -LiteralPath $_.FullName -Pattern '^//go:build\s+(.+)$' | Select-Object -First 1
    if ($line -and $line.Matches.Count -gt 0) {
        $tag = $line.Matches[0].Groups[1].Value.Trim()
        if ($tag -and $tag -notmatch '[\s,|&]') {
            $variants[$tag] = $tag
        }
    }
}

$requested = switch ($Variant.ToLower()) {
    "all"  { @($variants.Keys) }
    "core" { @("core") }
    default { @($Variant.ToLower()) }
}

foreach ($v in $requested) {
    if (-not $variants.Contains($v)) {
        Write-Host "unknown variant: $v (available: $($variants.Keys -join ', '))" -ForegroundColor Red
        exit 1
    }
}

foreach ($v in $requested) {
    $out = Join-Path $OutDir $v
    New-Item -ItemType Directory -Force -Path $out | Out-Null
    $tag = $variants[$v]
    $buildArgs = @("build", "-trimpath", "-ldflags", "-s -w", "-o", (Join-Path $out "mhub.exe"), "./cmd/mhub")
    if ($tag) {
        $buildArgs = @("build", "-tags", $tag, "-trimpath", "-ldflags", "-s -w", "-o", (Join-Path $out "mhub.exe"), "./cmd/mhub")
    }
    Write-Host "go $($buildArgs -join ' ')"
    & go @buildArgs
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
    Write-Host "built $v -> $(Join-Path $out 'mhub.exe')" -ForegroundColor Green
}

exit 0
