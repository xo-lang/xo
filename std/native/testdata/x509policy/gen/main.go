// Command gen writes want.txt: Go's crypto/x509 verdicts on the policy
// certificates of crypto/x509/testdata (copied beside it, from BoringSSL by
// way of Go's TestPoliciesValid), for std/native/x509_test.xo (task #1397).
//
// Run from std/native/testdata/x509policy: go run ./gen > want.txt
//
// Rows:
//
//	parse FILE ok|ERR
//	verify LEAF INTER CROSS ROOT POLICIES ok N|ERR
//
// CROSS is policy_root_cross_inhibit_mapping or "-", POLICIES a comma list
// of the test OIDs' last arcs or "-". Verify uses Go's public options
// only (CertificatePolicies), at 2026-01-01.
package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func load(name string) (*x509.Certificate, error) {
	b, err := os.ReadFile(name + ".pem")
	if err != nil {
		return nil, err
	}
	p, _ := pem.Decode(b)
	return x509.ParseCertificate(p.Bytes)
}

func main() {
	files, _ := filepath.Glob("policy_*.pem")
	sort.Strings(files)
	certs := map[string]*x509.Certificate{}
	var leaves, inters []string
	for _, f := range files {
		name := strings.TrimSuffix(f, ".pem")
		c, err := load(name)
		if err != nil {
			fmt.Printf("parse %s %s\n", name, err)
			continue
		}
		fmt.Printf("parse %s ok\n", name)
		certs[name] = c
		switch {
		case strings.HasPrefix(name, "policy_leaf"):
			leaves = append(leaves, name)
		case strings.HasPrefix(name, "policy_intermediate"):
			inters = append(inters, name)
		}
	}
	oid := func(n int) x509.OID {
		o, err := x509.OIDFromInts([]uint64{1, 2, 840, 113554, 4, 1, 72585, 2, uint64(n)})
		if err != nil {
			panic(err)
		}
		return o
	}
	sets := [][]int{nil, {1}, {2}, {3}, {1, 3}, {4, 5}}
	tops := [][2]string{
		{"-", "policy_root"},
		{"policy_root_cross_inhibit_mapping", "policy_root2"},
		{"policy_root_cross_inhibit_mapping", "policy_root"},
	}
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, l := range leaves {
		for _, in := range inters {
			for _, top := range tops {
				for _, set := range sets {
					opts := x509.VerifyOptions{
						Roots:         x509.NewCertPool(),
						Intermediates: x509.NewCertPool(),
						CurrentTime:   at,
					}
					opts.Roots.AddCert(certs[top[1]])
					opts.Intermediates.AddCert(certs[in])
					if top[0] != "-" {
						opts.Intermediates.AddCert(certs[top[0]])
					}
					ps := []string{}
					for _, n := range set {
						opts.CertificatePolicies = append(opts.CertificatePolicies, oid(n))
						ps = append(ps, fmt.Sprint(n))
					}
					p := strings.Join(ps, ",")
					if p == "" {
						p = "-"
					}
					chains, err := certs[l].Verify(opts)
					v := fmt.Sprintf("ok %d", len(chains))
					if err != nil {
						v = err.Error()
					}
					fmt.Printf("verify %s %s %s %s %s %s\n", l, in, top[0], top[1], p, v)
				}
			}
		}
	}
}
