# End-to-end test: build the harmless faketh12 stand-in that reserves the
# same addresses the real th12.exe is reported to use, then confirm
# pa1nk1ll3r.exe's win-condition write makes it exit on its own.
$ErrorActionPreference = 'Stop'
function Assert($cond, $msg) { if (-not $cond) { throw "FAILED: $msg" } else { Write-Host "ok: $msg" } }

$work = Join-Path $env:RUNNER_TEMP 'pk1'
New-Item -ItemType Directory -Force $work | Out-Null
cl.exe /nologo /O2 /GS- cmd\faketh12\main.c /link /SUBSYSTEM:CONSOLE /MACHINE:X86 /out:"$work\faketh12.exe" | Out-Host
Assert (Test-Path "$work\faketh12.exe") "faketh12.exe built"

go build -o "$work\pa1nk1ll3r.exe" .\cmd\pa1nk1ll3r
Assert (Test-Path "$work\pa1nk1ll3r.exe") "pa1nk1ll3r.exe built"

$out = Join-Path $work 'faketh12.out'
"" | Set-Content $out
$p = Start-Process -FilePath "$work\faketh12.exe" -RedirectStandardOutput $out -PassThru -WindowStyle Hidden

$deadline = (Get-Date).AddSeconds(10)
$line = $null
while (-not $line) {
  if ((Get-Date) -gt $deadline) { throw "FAILED: faketh12 never printed READY (check $out for its error)" }
  Start-Sleep -Milliseconds 100
  $line = Get-Content $out -TotalCount 1 -ErrorAction SilentlyContinue
}
Write-Host $line
Assert ($line -match '^READY') "faketh12 reserved its target addresses and is polling them"
Assert ($line -match 'diff_addr=0x004AEBD0') "difficulty address matches what pa1nk1ll3r targets by default"
Assert ($line -match 'score_addr=0x004B0C44') "score address matches what pa1nk1ll3r targets by default"

& "$work\pa1nk1ll3r.exe" -process faketh12.exe -yes
Assert ($LASTEXITCODE -eq 0) "pa1nk1ll3r.exe exited cleanly"

$deadline = (Get-Date).AddSeconds(10)
while (-not $p.HasExited) { if ((Get-Date) -gt $deadline) { throw "FAILED: faketh12 never saw the win condition" }; Start-Sleep -Milliseconds 100 }
Assert ($p.ExitCode -eq 0) "faketh12 exited 0 (it only does that on seeing the win condition)"
$result = Get-Content $out -Raw
Assert ($result -match 'WIN CONDITION MET: difficulty=3 score=21000000') "faketh12 logged the exact win condition pa1nk1ll3r wrote"

Write-Host "PASSED"
