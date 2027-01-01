// agentService runs cx-agent, a program of its own in a Worker, for the agent
// window of a desktop. The agent calls its desktop tool through two files,
// and agentControl answers them. The page sees only the talk.
(function () {
    "use strict";

    const folder = "/tmp/cx-agent";
    // cx confines the files of the agent to its working directory.
    const workFolder = folder + "/work";
    // The agent logs its calls of the model and the desktop, which a failed
    // request is sent again from, as agent-server of skycoin-cx-agents does.
    const hostCallLogName = "host-call-log.txt";
    const failedLogName = "host-call-log-failed.txt";
    const failedRepeatTask = "/llm-request-failed-repeat";
    // The outcome code of a talk that is too long for the model.
    const outcomeContextFull = "3";
    const programPath = "/opt/cx-agent/cx-agent.wasm";
    // What a new task tells the model of the talk so far, in characters.
    const talkSizeMax = 8 * 1024;

    // How much of an answer of the desktop the talk shows, in characters.
    const resultSizeMax = 256;

    let desktop = null;
    let process = null;
    let task = null;
    // The backend of the failed request that can be sent again, else null.
    let failedBackend = null;
    const talk = []; // {kind: "user", "agent", "tool", "result", "note" or "error", text}, and the outputs of a program
    const listeners = [];

    function talkAdd(kind, text, outputs) {
        talk.push({kind, text, ...outputs});
        changed();
    }

    function changed() {
        listeners.slice().forEach((listener) => listener());
    }

    // desktopSet names the desktop of this page: home, foldersRefused,
    // applications, applicationsWithPath and control(command), which resolves
    // the text of the answer. stop() ends its programs, and secretsHide(text)
    // takes secrets out of an answer.
    function desktopSet(newDesktop) {
        desktop = newDesktop;
        proc.registerURL(programPath, "cx-agent.wasm");
    }

    // taskText is what the model gets: the task after the talk so far. The
    // stand-in model has no use for the talk and follows the steps in text.
    function taskText(text, backend) {
        if (backend === "") {
            return agentExample.standInText(text);
        }
        const lines = talk.filter((entry) => entry.kind === "user" || entry.kind === "agent")
            .map((entry) => (entry.kind === "user" ? "User: " : "You: ") + entry.text);
        if (lines.length === 0) {
            return text;
        }
        return "The talk so far:\n" + lines.join("\n").slice(-talkSizeMax) + "\n\nThe new task of the user:\n" + text;
    }

    // requestsAnswer answers the calls of the agent until the task ends.
    function requestsAnswer(running) {
        agentDesktopLink.serve(folder, desktop, {
            active: () => task === running && !running.stopped,
            task: () => running,
            titleAdd: (title) => talkAdd("tool", title),
            resultAdd: (text, outputs) => {
                if (task !== running || running.cleared) {
                    return false;
                }
                talkAdd("result", text.length > resultSizeMax ? text.slice(0, resultSizeMax) + " ..." : text, outputs);
                return true;
            },
        });
    }

    // failureText says why a run failed, in words of the user. The agent
    // prints its reason as the answer.
    function failureText(code, output, errorText) {
        if (output.trim() !== "") {
            return output.trim();
        }
        const errors = errorText.split("\n").filter((line) => line !== "" && !line.startsWith("warning:"));
        return "The agent ended with status " + code + ". " + errors.slice(-3).join("\n");
    }

    // failedRequestLogged tells whether the last turn of a host call log ended
    // with a failed request that is worth sending again.
    function failedRequestLogged(logText) {
        const event = logText.split("\n").findLast((line) => line.startsWith("inbound\t") || line.startsWith("chat-turn-failure-event\t"));
        const fields = (event || "").split("\t");
        return fields.includes("llm-request-failed=1") && !fields.includes("outcome-code=" + outcomeContextFull);
    }

    function hostCallLogRead() {
        try {
            return new TextDecoder().decode(jsfs.readFile(workFolder + "/" + hostCallLogName));
        } catch {
            return "";
        }
    }

    // start gives the agent a task. shownText is what the talk shows of it.
    async function start(text, shownText) {
        if (task || text.trim() === "") {
            return;
        }
        const backend = agentSetting.backendRead();
        const modelText = taskText(text, backend);
        failedBackend = null;
        talkAdd("user", shownText || text);
        await run(backend, ["++task=" + modelText]);
    }

    // failedRequestRepeat sends the request that failed again, with the same
    // bytes. The agent takes the talk before it from the log of that run.
    async function failedRequestRepeat() {
        if (task || failedBackend === null || failedBackend !== agentSetting.backendRead()) {
            return;
        }
        talkAdd("note", "The failed request is sent again.");
        await run(failedBackend, ["++task=" + failedRepeatTask, "++llm-request-failed-log-file=" + failedLogName]);
    }

    // run runs the agent once and adds what came of it to the talk.
    async function run(backend, agentArguments) {
        const running = {allowAll: false, stopped: false};
        task = running;
        changed();
        let output = "";
        let errorText = "";
        let startError = "";
        let code = 1;
        try {
            if (!globalThis.crossOriginIsolated) {
                throw new Error("the page is not cross-origin isolated, so it cannot start the agent. Load it again");
            }
            if (backend !== "") {
                await agentSetting.backendReach(backend);
                if (running.stopped) {
                    throw new Error("stopped");
                }
            }
            jsfs.mkdirp(workFolder);
            agentDesktopLink.requestClear(folder);
            jsfs.writeFile(workFolder + "/" + hostCallLogName, "");
            const outputDecoder = new TextDecoder();
            const errorDecoder = new TextDecoder();
            process = proc.spawnWorker({
                path: programPath,
                argv: ["cx-agent", "--desktop-folder=" + folder, ...(backend === "" ? ["--model-stand-in"] : []),
                    "--file-system=os", "--enable=file,net,osproc,clock", "cx-agent", "++model-backend-url=" + (backend || "http://stand-in"),
                    "++host-calls=record", "++recording-file=" + hostCallLogName, ...agentArguments],
                env: {PATH: "/bin", HOME: folder, TMPDIR: "/tmp"},
                cwd: workFolder,
                stdout: (bytes) => { output += outputDecoder.decode(bytes, {stream: true}); },
                stderr: (bytes) => { errorText += errorDecoder.decode(bytes, {stream: true}); },
            });
            // The agent may change the desktop from here on.
            failedBackend = null;
            requestsAnswer(running);
            code = await process.exited;
        } catch (error) {
            startError = error.message;
        }
        process = null;
        agentPermission.cancel();
        // The last output arrives after the exit.
        await new Promise((resolve) => setTimeout(resolve, 0));
        const failure = startError || (code !== 0 ? failureText(code, output, errorText) : "");
        const logText = code !== 0 && !running.stopped && startError === "" ? hostCallLogRead() : "";
        if (failedRequestLogged(logText)) {
            jsfs.writeFile(workFolder + "/" + failedLogName, logText);
            failedBackend = backend;
        }
        task = null;
        if (running.cleared) {
            changed();
        } else if (running.stopped) {
            talkAdd("note", "Stopped.");
        } else if (failure !== "") {
            talkAdd("error", failure);
        } else {
            talkAdd("agent", output.trim());
        }
    }

    // exampleStart runs the example of the desktop.
    function exampleStart() {
        return start(agentExample.taskText(agentSetting.backendRead()), agentExample.request);
    }

    // stop ends the agent and the program that it runs.
    function stop() {
        if (!task) {
            return;
        }
        task.stopped = true;
        agentPermission.cancel();
        desktop.stop();
        if (process) {
            process.kill();
        }
    }

    // clear stops any task and empties the talk, so the next task starts with
    // no carried-over context. A stopped task adds nothing to the empty talk.
    function clear() {
        if (task) {
            task.cleared = true;
        }
        stop();
        talk.length = 0;
        failedBackend = null;
        changed();
    }

    // view is what an agent window shows.
    function view() {
        const backend = agentSetting.backendRead();
        return {talk: talk.slice(), running: task !== null, backend, failedRequest: task === null && failedBackend === backend};
    }

    globalThis.agentService = {
        desktopSet, start, failedRequestRepeat, exampleStart, stop, clear, view,
        changeListen: (listener) => { listeners.push(listener); },
        changeUnlisten: (listener) => { listeners.splice(listeners.indexOf(listener), 1); },
    };
})();
