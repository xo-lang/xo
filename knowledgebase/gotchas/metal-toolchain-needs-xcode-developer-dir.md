# The Metal Toolchain's metal is not found when the Command Line Tools are active

Status: Observed (xo-ai, 2026-11-23, task #819)

## Symptom

With Xcode 27.2 and its Metal Toolchain 27B47 installed, `xcrun -sdk macosx metal` still fails: `xcrun: error: unable to find utility "metal", not a developer tool or in PATH`.

## Cause

`xcode-select -p` is /Library/Developer/CommandLineTools. The Command Line Tools have no metal, and xcrun searches only the active developer directory. The toolchain is a mounted asset that Xcode's developer directory knows about (`xcrun -f metal` resolves under /var/run/com.apple.security.cryptexd/mnt/...MetalToolchain...).

## Fix

Run metal with `DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer` (metal 32023.922). `xcode-select -s` is a system change the owner decides. xo-lang/llm:engine/metal/kcheck.sh tries plain xcrun first and then Xcode's developer directory (decision 0766 stage 2), and fails with an install hint when neither has metal.
