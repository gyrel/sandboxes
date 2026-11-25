# Evidence harness for Windows slices (PLAN §5.7 S0.3). Mirrors collect.sh semantics.
# Usage: .\collect.ps1 START <slice-id> <os> <arch>
#        .\collect.ps1 FINISH <dir> ["limits text"]
param([Parameter(Mandatory)][string]$Mode, [Parameter(Mandatory)][string]$Arg1, [string]$Arg2 = "windows", [string]$Arg3 = "amd64")
$ErrorActionPreference = "Stop"
$root = if ($env:EVIDENCE_ROOT) { $env:EVIDENCE_ROOT } else { "$env:TEMP\rheic-evidence" }
if ($Mode -eq "START") {
    $utc = (Get-Date).ToUniversalTime().ToString("yyyyMMddTHHmmssZ")
    $dir = Join-Path $root (Join-Path (Join-Path $Arg1 (Join-Path $Arg2 $Arg3)) $utc)
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    $id = @"
identity:
  date_utc: $utc
  host: $([System.Environment]::OSVersion.VersionString)
  arch: $Arg3
  user: [sid-redacted]
  rsbx: $((rsbx --version 2>$null | Select-Object -First 1))
  sandboxesd: $((sandboxesd --version 2>$null | Select-Object -First 1))
method:
  args: $($args -join ' ')
"@
    Set-Content -Path (Join-Path $dir "env.txt") -Value $id -Encoding UTF8
    Write-Output $dir
} elseif ($Mode -eq "FINISH") {
    $dir = $Arg1
    if (-not (Test-Path $dir)) { throw "missing dir $dir" }
    Set-Content -Path (Join-Path $dir "LIMITS.txt") -Value $(if ($Arg2) { $Arg2 } else { "unspecified" }) -Encoding UTF8
    $hits = Get-ChildItem -Recurse -File $dir | Select-String -Pattern "RHEIC_CANARY_SECRET|sk-[A-Za-z0-9]{20,}|BEGIN (RSA|EC|OPENSSH) PRIVATE" -List
    if ($hits) { throw "canary hit inside evidence dir - scrub before storing" }
    $sums = Get-ChildItem -Recurse -File $dir | Where-Object Name -ne "SHA256SUMS" | ForEach-Object {
        $h = (Get-FileHash -Algorithm SHA256 $_.FullName).Hash.ToLower()
        $rel = $_.FullName.Substring((Resolve-Path $dir).Path.Length + 1) -replace '\\', '/'
        "$h  $rel"
    } | Sort-Object
    Set-Content -Path (Join-Path $dir "SHA256SUMS") -Value $sums -Encoding UTF8 -NoNewline
    Write-Output $dir
} else { throw "mode must be START or FINISH" }
