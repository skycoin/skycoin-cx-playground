#!/bin/sh
# Gets the CX dmsg packages and the Go peers of skywire-cx at a commit, and
# runs a local dmsg server with those peers until the file "running" is gone.
# The results folder is the working folder.
set -eu
commit=$1
git init -q source
git -C source fetch -q --depth 1 https://github.com/skycoin/skywire-cx "$commit"
git -C source checkout -q FETCH_HEAD
mkdir program
# Short names, as Go limits the length of a command line under js/wasm.
number=100
for file in $(make -s -C source --eval 'source-list: ; @echo $(SKYCHAT_CX)' source-list) cx-skychat/tests/skychat-exchange.cx; do
	number=$((number + 1))
	cp "source/$file" "program/$number.cx"
done
(cd source/cx-skychat/oracle && GOWORK=off go build -o ../../../oracle .)
(cd program && ls *.cx >sources.txt)
rm -rf source
touch running
# The peers end with their input, 5 minutes later at the latest.
{
	for _ in $(seq 300); do [ -e running ] && sleep 1; done | ./oracle local
} >program/go.log 2>&1 &
for _ in $(seq 100); do
	grep -q '^ready' program/go.log && exit 0
	sleep 0.1
done
exit 1
