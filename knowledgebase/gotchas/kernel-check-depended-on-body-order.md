# A kernel call was judged in the order bodies were checked

Status: Observed (2026-11-26, task #1017; fixed the same day)

## Symptom

`xo build` of xo-lang/llm:engine/metal failed in one second with dozens of XO1525 ("the kernel of this call is not
known to the checker") in a file nobody had changed, on a tree that built before it and three minutes after
it. The passing builds took 11 to 15 s.

## Cause

Decision 0770's check recorded a kernel field's name when the struct literal's body was checked and judged a
call when the call's body was checked. One second was the tell: the module check cache had skipped the module
(every body had a front end cache entry when its module entry was written), some entries were gone by the
time they were replayed (two builds of nearly the same tree shared the cache), and the body built from source
was checked alone, with no literal read in that process. The driver drops such a build and checks the module
in full, but the lone check's errors stopped it first. The same order dependence failed a call written above
its literal, and a dependency module whose calling body the build reached first.

## Fix

The checker (decision 0770, "A call is judged by the program..."): calls on a kernel field with no name yet
wait for the end of the check. To reproduce a skipped module's lone check on purpose: `XO_WHOLE_BUILD=off` (so
a warm build reaches the module check's skip instead of being answered whole), a private cache
(`XO_CACHE_HOME`), a cold build, a warm one, then remove the packs' `fe` directories (internal/arm64
`removeFeEntries`) and build again.

Task #1019 removed the exception this fix left (unknown kernels unreported in a module checked as the build
goes): the names travel in the check cache entry, and calls that still wait are judged at the build's end.
Its test found two more forms of the same trap: a failed build stored cache entries (a module's check entry,
a body's front end entry) that the next build replayed without the check that had failed.

## The general trap

A check that reads what another body's check wrote is order dependent, and bodies are not always checked in
file order or all at once: a lazy dependency (decision 0517), the runtime (0247), a skipped module's leftover
body (`XO_CHK_CACHE=auto`). Such a check either gathers its facts before any body is judged or judges at the
end; and a very short failing build of an unchanged tree means a cached path, not a slow one.
