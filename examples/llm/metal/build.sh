#!/bin/sh
# Builds libxometal.dylib beside this script (macOS, the Metal framework).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
clang -O2 -fobjc-arc -fPIC -shared -framework Foundation -framework Metal \
  -install_name "$here/libxometal.dylib" -o "$here/libxometal.dylib" "$here/xometal.m"
echo "built $here/libxometal.dylib"
