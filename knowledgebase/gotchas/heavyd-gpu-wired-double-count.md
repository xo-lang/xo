# heavyd counted a Metal shared buffer twice

Status: Observed (2026-11-24)

**Symptom.** heavyd stopped xo-ai's job q29, which held a 15.5 GB Metal pool,
with "memory 33270 MB (16885 MB of it wired for the GPU) over HEAVY_MAX_GB=24".

**Cause.** Task #923 added the system's wired-memory growth to the job's
tree RSS. A shared buffer the job allocates is resident in its tree and
wired for the GPU at the same time, so the sum counted it twice. Only
wired pages that no process measure shows, such as a mapped file read
through newBufferWithBytesNoCopy (#923's q11), belong on top of RSS.

**Fix.** The watch charges the larger of the tree's resident memory and the
GPU wired figure, not their sum (scripts/lead/heavyd/watch.go;
TestCheckGPUSharedBufferNotDoubled). A job that holds both a large heap and
a large unmapped wired region is undercounted; the host-wide free-memory
admission still covers that case.
