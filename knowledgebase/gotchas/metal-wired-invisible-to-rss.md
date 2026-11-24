# Metal's wired file pages are in no process figure

Observed 2026-11-24 (task #923, xo-ai's q11 in
bench/results/qwen3-moe-by-need-2026-11-24.md).

**Symptom.** The 26B model server held 13.5 GB of weights, read through
Metal buffers made over its mapped weight files, and heavy.sh's 32 GB cap
never saw them: the job's tree looked small while the Mac's free memory
fell.

**Cause.** Pages a `newBufferWithBytesNoCopy` buffer over a mapped file
makes resident are wired by the kernel for the GPU and charged to no
process. Measured with a 2 GB file (~/xo-lead/notes/xw-1/923/wire.m, now
scripts/lead/heavyd/testdata/gpuwire.m): the system's wired pages rose by
about 2.2 GB while the process showed RSS 13 MB, phys_footprint (top's
MEM) 183 MB, proc_pid_rusage wired 176 MB, and vmmap's mapped file 688 KB
resident. phys_footprint, RSS and vmmap all miss them; only vm_stat's
"Pages wired down" shows them.

**Fix.** heavyd charges a job whose tree holds a GPU client (ioreg -c
IOGPUDeviceUserClient, its IOUserClientCreator pid) the system's wired
growth since its first client appeared (scripts/lead/heavyd/gpu.go;
TestGPUWiredCapStops stops the real stub under a 1 GB cap). When measuring
a Metal program's memory by hand, read vm_stat's wired pages before and
after, never RSS or footprint alone.
