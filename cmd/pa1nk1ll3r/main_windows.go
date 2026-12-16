//go:build windows

// pA1N K1ll3r 0001 rescues a Windows PC on which rensenWare is active.
//
// rensenWare does not keep its unlock key on disk, and killing its process
// or restarting the PC loses the key for good (its own "Forcer" tool README
// says this explicitly). Its own published code shows it polls a process
// named "th12" (the Touhou 12 game it demands you play) and reads two fixed
// memory addresses from it: the difficulty level and the score. Once it
// sees Lunatic difficulty and a score over 200,000,000, it writes its
// encryption key to the Desktop and proceeds to decrypt on its own.
//
// This tool never touches rensenWare's own process. It only finds a running
// process named th12 (or th12.exe) and writes the two values rensenWare is
// already watching for, so rensenWare's own, untouched logic does the rest
// — exactly the technique the original author published as "Forcer", which
// is why nobody ever had to beat the game for real.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Artfical/pA1N-K1ll3r-0001/internal/mem"
	"golang.org/x/sys/windows"
)

var (
	processName = flag.String("process", "th12.exe", "name of the th12 process to patch")
	diffAddr    = flag.Uint64("diff-addr", 0x004AEBD0, "address rensenWare reads for difficulty")
	scoreAddr   = flag.Uint64("score-addr", 0x004B0C44, "address rensenWare reads for score")
	scoreValue  = flag.Uint("score", 21000000, "raw score to write (displayed score = this x10; need > 20000000)")
	yes         = flag.Bool("yes", false, "do not wait for the Enter key")
)

func say(f string, a ...any) { fmt.Printf(f+"\n", a...) }
func pause() {
	if !*yes {
		fmt.Print("Press Enter to continue... ")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
}

func main() {
	flag.Parse()
	say("pA1N K1ll3r 0001 - rensenWare rescue (via the th12 win condition)\n")
	say("This does not touch rensenWare itself. It only sets the Lunatic/200M+")
	say("win condition in the %s process that rensenWare is already watching.\n", *processName)

	pid, err := mem.FindProcessByName(*processName)
	if err != nil {
		say("Could not find a running %s process: %v", *processName, err)
		say("Start it (the real game, or our 'faketh12' test target) first.")
		os.Exit(1)
	}
	say("Found %s as PID %d.", *processName, pid)

	h, err := windows.OpenProcess(windows.PROCESS_VM_READ|windows.PROCESS_VM_WRITE|windows.PROCESS_VM_OPERATION|windows.PROCESS_QUERY_INFORMATION, false, pid)
	if err != nil {
		say("Could not open PID %d: %v (try running as administrator)", pid, err)
		os.Exit(1)
	}
	defer windows.CloseHandle(h)

	before := mem.Snapshot(h, *diffAddr, *scoreAddr)
	say("Current values — difficulty byte: %#02x, score: %d", before.Diff, before.Score)
	say("About to write difficulty=3 (Lunatic) and score=%d (shows as %d).", *scoreValue, *scoreValue*10)
	pause()

	if err := mem.WriteWinCondition(h, *diffAddr, *scoreAddr, byte(3), uint32(*scoreValue)); err != nil {
		say("Write failed: %v", err)
		os.Exit(1)
	}

	after := mem.Snapshot(h, *diffAddr, *scoreAddr)
	if after.Diff != 3 || after.Score != uint32(*scoreValue) {
		say("Verification failed: read back difficulty=%#02x score=%d", after.Diff, after.Score)
		os.Exit(1)
	}
	say("Verified: difficulty is now Lunatic, score is now %d.", after.Score)

	say("\nrensenWare polls this every moment it's running; give it a few seconds.")
	say("If it was waiting on this exact condition, it should now write its key")
	say("to the Desktop and proceed on its own — nothing more to run here.")
	_ = time.Second
	_ = strings.TrimSpace
}
