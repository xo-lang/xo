module publicsuffixref

go 1.26.0

require golang.org/x/net v0.60.0

// The list std/publicsuffix's tables were generated from (its VERSION
// names git revision d6c92f1), so both use the same publicsuffix.org
// snapshot.
replace golang.org/x/net => ../../../scripts/stdcorpus/psloracle/xnet
