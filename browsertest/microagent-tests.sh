#!/bin/sh
# microagent-tests.sh writes the browser test folders of the micro agents
# from skycoin-cx-playground-android at the commit of the
# microagents-cx.tools module that go.mod pins: a replay test per agent and
# a codingbench test per agent and task of the scripted-stub run. Run it
# from browsertest/ after a bump of that pin.
set -eu
commit=$(go list -m -f '{{.Version}}' github.com/skycoin/skycoin-cx-playground-android/microagents-cx.tools | sed 's/.*-//')
microagents=$(go mod download -json "github.com/skycoin/skycoin-cx-playground-android@$commit" | sed -n 's/.*"Dir": "\(.*\)",/\1/p')

for agent in femtoclaw mimiclaw zclaw; do
	dir=tests/microagent-$agent-replay
	mkdir -p "$dir"
	cat > "$dir/steps.txt" <<EOF
# Replays the $agent CX port twice from the tape of its replay-determinism
# test in $agent-cx.test, on the wasm build of cx in a Worker. Replay needs
# no model and no network.
open /
wait-text #status Ready.
files \$microagents/$agent-cx /home/cx/agent/port
files \$microagents/$agent-cx.test/replay-determinism.tape.txt /home/cx/run
spawn first /home/cx/run cx --file-system=os --enable=file,net,osproc,clock /home/cx/agent/port ++mode=replay ++tape=replay-determinism.tape.txt
spawn second /home/cx/run cx --file-system=os --enable=file,net,osproc,clock /home/cx/agent/port ++mode=replay ++tape=replay-determinism.tape.txt
EOF
	cat > "$dir/expect.txt" <<EOF
exit first 0
exit second 0
file-equals first.stdout \$microagents/$agent-cx.test/replay-determinism.expected-output.txt
file-equals second.stdout \$microagents/$agent-cx.test/replay-determinism.expected-output.txt
EOF
done

# The tasks are the ones these tests covered before codingbench grew to 31
# tasks, under their new names. write-notes-file left the benchmark.
# zclaw has no file tools, so codingbench runs femtoclaw and mimiclaw only.
tasks="fix-bug-compile-error-in-three-files fix-bug-greeting-typo
fix-bug-remove-debug-print fix-bug-sum-off-by-one
organize-files-change-setting-in-config organize-files-copy-template
organize-files-move-function organize-files-rename-global
write-program-fizzbuzz write-program-hello write-program-square-function"
for agent in femtoclaw mimiclaw; do
	for task in $tasks; do
		run=scripted-stub.$agent.$task
		dir=tests/codingbench-$agent-$task
		mkdir -p "$dir"
		files=""
		if ls "$microagents/codingbench-cx/$task.spiffs+"* > /dev/null 2>&1; then
			files="files-flat \$microagents/codingbench-cx/$task.spiffs+ /home/cx/run/spiffs"
		fi
		cat > "$dir/steps.txt" <<EOF
# Replays the scripted-stub tape of codingbench task $task with the $agent
# CX port in the browser, with ++apply=1, which writes the files the agent
# wrote. The files come back to the host, and codingbench -mode judge
# judges them with the task's check.txt and the native cx.
open /
wait-text #status Ready.
eval jsfs.mkdirp("/home/cx/run/spiffs/sessions")
$files
files \$microagents/$agent-cx /home/cx/agent/port
files \$microagents/codingbench-cx.test/$run.tape.txt /home/cx/run
spawn replay /home/cx/run cx --file-system=os --enable=file,net,osproc,clock /home/cx/agent/port ++mode=replay ++tape=$run.tape.txt ++apply=1
pull /home/cx/run/spiffs spiffs
host check spiffs \$CODINGBENCH -mode judge -dir \$microagents -cx \$CX -tasks $task -tree .
EOF
		cat > "$dir/expect.txt" <<EOF
exit replay 0
file-equals replay.stdout \$microagents/codingbench-cx.test/$run.output.txt
exit check 0
contains check.stdout solved
EOF
	done
done
