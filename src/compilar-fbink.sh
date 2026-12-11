#!/bin/sh
# uso: build_fbink.sh <pasta do FBInk> <saida>
cd "$1" || exit 1
"${ZIG:-zig}" cc -target arm-linux-musleabi -mcpu=cortex_a8 -O2 -static -s -w -fno-sanitize=undefined \
  -D_GNU_SOURCE -DNDEBUG "-DFBINK_VERSION=\"$(git rev-parse --short HEAD)\"" \
  -DFBINK_FOR_KINDLE -DFBINK_MINIMAL -DFBINK_WITH_DRAW -DFBINK_WITH_BITMAP -DFBINK_WITH_IMAGE \
  fbink.c cutef8/utf8.c cutef8/dfa.c qimagescale/qimagescale.c fbink_cmd.c -lm -o "$2"
