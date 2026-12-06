#!/bin/bash
# std/image's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop image` from the checkout's root with
# XO_CLI set. The real library: each Go-reference property of
# std/image_test.xo (testing.reference) sends generated input to its
# internal/goref program, which answers with Go's image, image/color, image/draw and golang.org/x/image/draw; every answer must
# match.
set -u
set -o pipefail
total=0
props=(
  "std/image's colors, models, images and draws are Go's image, image/color and image/draw"
  "Image.scale is golang.org/x/image/draw's Scale"
)
for p in "${props[@]}"; do
  out=$("$XO_CLI" test --std-module=image --fuzz="$p" --cases=1000 --ref 2>&1)
  rc=$?
  echo "$out" | tail -8
  if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
    echo "interop: the property \"$p\" failed or ran nothing"
    exit 1
  fi
  total=$((total + 1))
done
v=$(go env GOVERSION)
[ -n "$v" ] || { echo "interop: no Go version"; exit 1; }
echo "measure: Go's image, image/color, image/draw and golang.org/x/image/draw ${v} through internal/goref: 1,000 generated cases of each of ${total} reference properties (std/image's colors, models, images and draws are Go's image, image/color and image/draw; Image.scale is golang.org/x/image/draw's Scale), every answer matched"
