/* faketh12.c — a harmless stand-in for th12.exe used only by our tests.
 * rensenWare's own published code (RansomNote.cs) reads a difficulty byte at
 * absolute address 0x004AEBD0 and a 4-byte score at 0x004B0C44 from a
 * process named "th12". We reserve those exact addresses with VirtualAlloc
 * (independent of wherever this EXE's own image happens to load) so our
 * tool can be tested against the very same addresses it targets in the real
 * game, without needing the real game or any part of rensenWare itself. */
#include <stdio.h>
#include <stdint.h>
#include <windows.h>

#define DIFF_ADDR  ((unsigned char*)0x004AEBD0u)
#define SCORE_ADDR ((unsigned int*)0x004B0C44u)
/* VirtualAlloc(MEM_RESERVE) requires the base to sit on a 64 KB allocation
 * granularity boundary, not just a page boundary — 0x004AE000 isn't one, so
 * Windows silently rounds it down to 0x004A0000 instead of honoring it.
 * 0x004A0000 is 64 KB-aligned and the whole reserved range below still
 * covers both target addresses (0x004AEBD0 and 0x004B0C44). */
#define PAGE_BASE  ((void*)0x004A0000u)
#define PAGE_SIZE  0x20000u

int main(void) {
    void *p = VirtualAlloc(PAGE_BASE, PAGE_SIZE, MEM_RESERVE | MEM_COMMIT, PAGE_READWRITE);
    if (p == NULL) {
        printf("VirtualAlloc at %p failed: error %lu\n", PAGE_BASE, GetLastError());
        fflush(stdout);
        return 2;
    }
    if (p != PAGE_BASE) {
        printf("VirtualAlloc did not honor the requested address: got %p, wanted %p\n", p, PAGE_BASE);
        fflush(stdout);
        return 3;
    }
    *DIFF_ADDR = 0;
    *SCORE_ADDR = 0;
    printf("READY pid=%lu diff_addr=0x%08X score_addr=0x%08X\n", GetCurrentProcessId(),
           (unsigned int)(uintptr_t)DIFF_ADDR, (unsigned int)(uintptr_t)SCORE_ADDR);
    fflush(stdout);

    for (;;) {
        if (*DIFF_ADDR == 3 && *SCORE_ADDR > 20000000u) {
            printf("WIN CONDITION MET: difficulty=%u score=%u\n", *DIFF_ADDR, *SCORE_ADDR);
            fflush(stdout);
            return 0;
        }
        Sleep(50);
    }
}
