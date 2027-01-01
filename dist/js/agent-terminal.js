// agentTerminal runs cx-tui, the terminal interface of cx-agent, in a Worker
// and keeps what its terminal shows. It gives cx-tui the lines that the user
// types, and agentControl answers its desktop tool. cx-tui is not changed.
(function () {
    "use strict";

    const folder = "/tmp/cx-agent";
    // cx confines the files of cx-tui to its working directory.
    const workFolder = folder + "/work";
    const sourceFolder = folder + "/cx-tui";
    const programPath = "/opt/cx-agent/cx-agent.wasm";
    const screenLineCountMax = 1024;
    const screenLineCountDropped = 256;
    const callCountMax = 256;
    const requestPrompt = "you> ";
    const sourcePrompt = "cx| ";
    const escapeSequence = /^\x1b\[([0-9;]*)([A-Za-z])/;
    const styles = {1: "bold", 2: "dim", 31: "red", 32: "green", 36: "cyan"};

    let desktop = null;
    // The run of cx-tui, null before the first one and after /quit. prompted is
    // true once it has asked for a line.
    let session = null;
    // A line is {style, text}. The last one has no line end yet.
    let screenLines = [{style: "text", text: ""}];
    // How many lines left screenLines since the last clear.
    let screenLineFirst = 0;
    let calls = [];
    const listeners = [];

    function changed() {
        listeners.forEach((listener) => listener());
    }

    // screenWrite takes text as a terminal does. A line has the style of its
    // first character, and a bold line that turns green is a prompt.
    function screenWrite(screen, text) {
        let rest = screen.unread + text;
        while (rest !== "") {
            const line = screenLines.at(-1);
            if (rest[0] === "\x1b") {
                const found = escapeSequence.exec(rest);
                if (!found) {
                    if (rest.length < 16) {
                        break;
                    }
                    rest = rest.slice(1);
                    continue;
                }
                rest = rest.slice(found[0].length);
                if (found[2] === "J") {
                    screenLines = [{style: "text", text: ""}];
                    screenLineFirst = 0;
                } else if (found[2] === "m") {
                    const style = styles[Number(found[1])] || "text";
                    screen.style = screen.style === "bold" && style === "green" ? "prompt" : style;
                }
            } else if (rest[0] === "\n") {
                rest = rest.slice(1);
                screenLines.push({style: "text", text: ""});
                // The oldest lines leave 256 at a time, so most changes only
                // add lines, which the window AGENT takes faster.
                if (screenLines.length > screenLineCountMax) {
                    screenLines = screenLines.slice(screenLineCountDropped);
                    screenLineFirst += screenLineCountDropped;
                }
            } else {
                const end = rest.search(/[\x1b\n]/);
                const part = end < 0 ? rest : rest.slice(0, end);
                if (line.text === "") {
                    line.style = screen.style;
                }
                line.text += part;
                rest = rest.slice(part.length);
            }
        }
        screen.unread = rest;
        changed();
    }

    // pageLineAdd adds a line of the page itself, below what cx-tui wrote.
    function pageLineAdd(style, text) {
        if (screenLines.at(-1).text !== "") {
            screenLines.push({style: "text", text: ""});
        }
        screenLines.splice(-1, 1, {style, text}, {style: "text", text: ""});
        changed();
    }

    // promptShown is the prompt at which cx-tui waits for a line, else "".
    function promptShown() {
        const line = screenLines.at(-1);
        const waiting = session !== null && !session.lineSending && line.style === "prompt";
        return waiting && [requestPrompt, sourcePrompt].includes(line.text) ? line.text : "";
    }

    function running() {
        return session !== null && (session.lineWaiting || promptShown() === "");
    }

    // desktopSet names the desktop of this page, as agentService.desktopSet does.
    function desktopSet(newDesktop) {
        desktop = newDesktop;
        proc.registerURL(programPath, "cx-agent.wasm");
    }

    let sourcesLoaded = null;

    // sourcesLoad writes the program, and beside the files of the user its
    // example programs.
    function sourcesLoad() {
        sourcesLoaded = sourcesLoaded || (async () => {
            const response = await fetch("cx-tui.json");
            if (!response.ok) {
                throw new Error("cx-tui.json: " + response.status);
            }
            for (const [name, text] of Object.entries(await response.json())) {
                const path = (name.endsWith(".cx") ? sourceFolder : workFolder) + "/" + name;
                jsfs.mkdirp(path.slice(0, path.lastIndexOf("/")));
                jsfs.writeFile(path, text);
            }
        })().catch((error) => {
            sourcesLoaded = null;
            throw error;
        });
        return sourcesLoaded;
    }

    // start starts cx-tui, unless it runs.
    async function start() {
        if (session) {
            return;
        }
        const backend = agentSetting.backendRead();
        const starting = {backend, turn: {allowAll: false, stopped: false}, prompted: false, lineWaiting: false, lineSending: false, process: null, errorText: "", screen: {style: "text", unread: ""}};
        session = starting;
        changed();
        let code = 1;
        let startError = "";
        try {
            if (!globalThis.crossOriginIsolated) {
                throw new Error("the page is not cross-origin isolated, so it cannot start cx-agent. Load it again");
            }
            await sourcesLoad();
            if (session !== starting) {
                return;
            }
            agentDesktopLink.requestClear(folder);
            const outputDecoder = new TextDecoder();
            const errorDecoder = new TextDecoder();
            starting.process = proc.spawnWorker({
                path: programPath,
                argv: ["cx-agent", "--desktop-folder=" + folder, ...(backend === "" ? ["--model-stand-in"] : []),
                    "--file-system=os", "--output-mode=instant", "--enable=file,osproc,clock,compiler,cxir", sourceFolder,
                    "++host-calls=live", "++inbound-file=tui-inbound-none.txt", "++model-backend-url=" + (backend || "http://stand-in")],
                env: {PATH: "/bin", HOME: folder, TMPDIR: "/tmp"},
                cwd: workFolder,
                stdin: "pipe",
                stdout: (bytes) => {
                    if (session === starting) {
                        screenWrite(starting.screen, outputDecoder.decode(bytes, {stream: true}));
                        starting.prompted = starting.prompted || promptShown() !== "";
                        backendApply();
                    }
                },
                stderr: (bytes) => { starting.errorText += errorDecoder.decode(bytes, {stream: true}); },
            });
            // A call that agentControl refuses at once has no title.
            let title = "";
            agentDesktopLink.serve(folder, desktop, {
                active: () => session === starting,
                task: () => starting.turn,
                titleAdd: (text) => { title = text; },
                resultAdd: (text, outputs) => {
                    if (session === starting) {
                        calls = [...calls, {title, text, ...outputs}].slice(-callCountMax);
                        title = "";
                    }
                    return session === starting;
                },
            });
            code = await starting.process.exited;
        } catch (error) {
            startError = error.message;
        }
        // The last output arrives after the exit.
        await new Promise((resolve) => setTimeout(resolve, 0));
        if (session !== starting) {
            return;
        }
        end();
        if (startError !== "" || code !== 0) {
            const errors = starting.errorText.split("\n").filter((line) => line !== "" && !line.startsWith("warning:"));
            pageLineAdd("red", startError || ["cx-agent ended with status " + code + ".", ...errors.slice(-3)].join(" "));
        }
        pageLineAdd("dim", "Press Enter to start cx-agent again.");
    }

    // end ends cx-tui with an open question and the program that it runs.
    function end() {
        const ended = session;
        session = null;
        ended.turn.stopped = true;
        agentPermission.cancel();
        desktop.stop();
        ended.process?.kill();
    }

    // backendApply starts cx-tui again after the setting changed, once it waits
    // for a line, as it takes the address only at its start.
    function backendApply() {
        if (promptShown() === requestPrompt && session.backend !== agentSetting.backendRead()) {
            end();
            pageLineAdd("dim", "The setting for the model changed. A new conversation starts.");
            start();
        }
    }

    // promptWait resolves true when cx-tui waits for a line. The line that waits
    // for the prompt is work of cx-tui, so no other one overtakes it.
    async function promptWait() {
        start();
        backendApply();
        const waiting = session;
        waiting.lineWaiting = true;
        while (session === waiting && promptShown() === "") {
            await new Promise((resolve) => setTimeout(resolve, 20));
        }
        waiting.lineWaiting = false;
        return session === waiting;
    }

    // lineEnter types a line. shownText is what the terminal shows of it.
    async function lineEnter(text, shownText = text) {
        if (session === null && text === "") {
            start();
            return;
        }
        if (session?.lineWaiting || (session?.prompted && running()) || !await promptWait()) {
            return;
        }
        const entered = session;
        const prompt = promptShown();
        const request = prompt === requestPrompt && text.trim() !== "" && !text.startsWith("/");
        entered.turn = {allowAll: false, stopped: false};
        entered.lineSending = true;
        screenWrite(entered.screen, shownText + "\n");
        let sent = text;
        if (request && entered.backend === "") {
            sent = agentExample.standInText(text);
        } else if (request) {
            try {
                await agentSetting.backendReach(entered.backend);
            } catch (error) {
                if (session === entered) {
                    entered.lineSending = false;
                    pageLineAdd("red", error.message);
                    screenLines.splice(-1, 1, {style: "prompt", text: prompt});
                    changed();
                }
                return;
            }
        }
        if (session === entered) {
            entered.process.stdin.write(new TextEncoder().encode(sent.replace(/\s*\n/g, " ") + "\n"));
            entered.lineSending = false;
            changed();
        }
    }

    // exampleStart types the example task.
    async function exampleStart() {
        if (session?.lineWaiting || (session?.prompted && promptShown() !== requestPrompt)) {
            return;
        }
        await lineEnter(agentExample.taskText(agentSetting.backendRead()), agentExample.request);
    }

    // stop ends cx-tui while it works, as Ctrl+C does in a terminal, and starts
    // it again.
    function stop() {
        if (!running()) {
            return;
        }
        end();
        pageLineAdd("dim", "Stopped. A new conversation starts.");
        start();
    }

    // clear empties the terminal and starts a new conversation.
    function clear() {
        if (session) {
            end();
        }
        screenLines = [{style: "text", text: ""}];
        screenLineFirst = 0;
        calls = [];
        start();
    }

    // view is what the window shows. calls has the calls of the desktop tool
    // with their answers, and the numbers of a program that ran.
    function view() {
        return {lines: screenLines.slice(), lineFirst: screenLineFirst, running: running(), backend: agentSetting.backendRead(), calls: calls.slice()};
    }

    globalThis.agentTerminal = {
        desktopSet, start, lineEnter, exampleStart, stop, clear, backendApply, view,
        changeListen: (listener) => { listeners.push(listener); },
    };
})();
