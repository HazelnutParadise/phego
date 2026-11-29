#!/bin/zsh
# usage: run.sh <dir> <glob> <tag>   -> writes <tag>.php.txt <tag>.new.txt <tag>.old.txt
R=/private/tmp/claude-501/-Users-timlai--claude-spares-spare-g99qwH/988cf4cf-41a5-4e63-a854-e02a38a13e41/scratchpad/review2
D=$1; G=$2; T=$3
IMG=php@sha256:add6a138b6bd07edd645088917c081579f6e0d52d3c4361aff9d9309e6ebf9d9
: > $R/$T.php.txt
for f in $D/$~G(N); do
  b=${f:t}
  { print "=== $b"; docker run --rm --network none -v $f:/w/t.php:ro $IMG php -n /w/t.php 2>/dev/null; print "\n[exit=$?]"; } >> $R/$T.php.txt
done
(cd /Users/timlai/phego-wt/w17-stage8b/internal/runtime && PROBE_DIR=$D PROBE_GLOB=$G PROBE_OUT=$R/$T.new.txt go test -overlay $R/overlay_new.json -run 'TestReviewProbe$' -count=1 . > $R/$T.new.log 2>&1)
(cd $R/old/internal/runtime && PROBE_DIR=$D PROBE_GLOB=$G PROBE_OUT=$R/$T.old.txt go test -overlay $R/overlay_old.json -run 'TestReviewProbe$' -count=1 . > $R/$T.old.log 2>&1)
