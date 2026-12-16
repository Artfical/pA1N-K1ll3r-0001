# pA1N K1ll3r 0001 — rensenWare

[![Sponsored by Yiğit Hosting](assets/yigit-hosting.png)](https://yigithosting.com)

The second release in ASI's malware-rescue series (the first, for MEMZ, is at
[Artfical/pA1N-K1ll3r](https://github.com/Artfical/pA1N-K1ll3r)). This one
targets **rensenWare**, the 2017 ransomware that encrypts your files with
AES-256-CBC and holds the only copy of the key in memory — kill its process
or restart the PC and the key, and your files, are gone for good.

## How it actually gets fixed

rensenWare doesn't ask for money. Its own published code (the `RansomNote.cs`
file its author archived) runs a background thread that opens a process
named `th12` — the bullet-hell game *Touhou 12: Undefined Fantastic Object*
it demands you play — and reads two fixed memory addresses from it: a
difficulty byte at `0x004AEBD0` and a score at `0x004B0C44`. Once it reads
difficulty `3` (Lunatic) and a score over 20,000,000 (displayed as ×10, i.e.
200,000,000+), it writes its AES key and IV to your Desktop and moves on to
decrypting.

The ransomware's own author published exactly this fix as a tool called
"Forcer": *"DO NOT TRY TO TERMINATE RENSENWARE OR YOUR PC... You just start
Touhou Project game and this tool."* It never touches rensenWare's process —
it only sets the win condition in `th12`'s memory, and rensenWare's own
unmodified logic does the rest.

**This tool reproduces that technique.** It finds a running process named
`th12` (the real game, or a stand-in), writes difficulty `3` and a score
above the threshold to those same two addresses, reads them back to confirm,
and stops. It never opens, reads, writes to, or terminates rensenWare's own
process.

## What this tool does *not* do

- It does **not** decrypt your files itself. It has no AES implementation,
  because it doesn't need one: it makes a still-running, untouched
  rensenWare do what it would do if you had actually won the game.
- It does **not** know rensenWare's own executable or process name — no
  source we found states it. That's fine, because the fix was never about
  rensenWare's process; it's about `th12`'s.
- It will **not** help if rensenWare has already crashed or the PC has
  already been restarted. By rensenWare's own author's account, the key
  only ever lived in that one process's memory.

## A real limit of this release

Unlike MEMZ (release 0000), rensenWare's author never published the full
source — only one partial file, archived after deciding, in their own
words, not to share the rest with anyone. We built this from that partial
file plus vendor write-ups (Wikipedia, WatchGuard), not from the complete
original. The two addresses above are hardcoded in *that* published code,
for *that* specific build of `th12.exe`; if your rensenWare or your game
build differs, override them with `-diff-addr` and `-score-addr`.

## Usage

Run as administrator, with the real Touhou 12 (or any process literally
named `th12.exe`) already running:

```
pa1nk1ll3r.exe
```

Flags: `-process` (default `th12.exe`), `-diff-addr`, `-score-addr`, `-score`
(raw value to write; default 21000000), `-yes` (skip the confirmation
prompt).

## Testing

No part of rensenWare or the real game is in this repository. CI (see
`.github/workflows/test.yml`) builds a tiny harmless program,
`cmd/faketh12`, that reserves the exact same two memory addresses with
`VirtualAlloc` and polls them the way the leaked code describes, then
confirms this tool's write makes it detect the win condition and exit — the
same end-to-end behaviour rensenWare's own author's "Forcer" tool relied on,
without ever running rensenWare itself.

No warranty. This repository contains no malware.
