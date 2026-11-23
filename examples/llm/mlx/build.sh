#!/bin/sh
# Builds libxomlx.dylib beside this script from xomlx.cpp and an MLX
# install (its include/ and lib/ with libmlx.dylib and mlx.metallib; the
# `mlx` Python wheel has both: MLX_DIR=<site-packages>/mlx).
set -eu
: "${MLX_DIR:?set MLX_DIR to an MLX install (the directory holding include/ and lib/)}"
here=$(cd "$(dirname "$0")" && pwd)
clang++ -std=c++20 -O2 -fPIC -shared \
  -I"$MLX_DIR/include" -L"$MLX_DIR/lib" -lmlx \
  -Wl,-rpath,"$MLX_DIR/lib" \
  -install_name "$here/libxomlx.dylib" \
  -o "$here/libxomlx.dylib" "$here/xomlx.cpp"
echo "built $here/libxomlx.dylib"
