// osAgent joins DEEPLINE to the agent. DEEPLINE gets a command as a file and
// answers in another, see src/cxoscontrol of examples/cxos. The page starts
// programs, as CX in DEEPLINE cannot.
(function () {
    "use strict";

    const home = "/home/cx";
    // DEEPLINE reaches only files below its home folder.
    const linkFolder = home + "/deepline/agent-link";
    const requestPath = linkFolder + "/request.txt";
    const answerPath = linkFolder + "/answer.txt";
    const secretFolder = home + "/skychat";
    // A command in here runs without a question, see os-term.js.
    const termLinkFolder = home + "/deepline/term-link";
    const answerMillisecondsMax = 10000;

    let requestNumber = 0;
    let program = null;

    function fileText(path) {
        const bytes = jsfs.readFile(path);
        return bytes === null ? "" : new TextDecoder().decode(bytes);
    }

    // windowControl gives a command to DEEPLINE and waits for its answer.
    async function windowControl(command) {
        requestNumber++;
        const lines = ["number " + requestNumber];
        for (const field of ["operation", "window", "application", "x", "y"]) {
            if (command[field] !== undefined) {
                lines.push(field + " " + command[field]);
            }
        }
        jsfs.mkdirp(linkFolder);
        jsfs.writeFile(requestPath, lines.join("\n") + "\nend\n");
        const start = performance.now();
        while (performance.now() - start < answerMillisecondsMax) {
            const [number, failed, ...text] = fileText(answerPath).split("\n");
            // The last two parts are the line end and the text after it.
            if (number === "number " + requestNumber && text.length >= 2 && text.at(-2) === "end") {
                const answer = text.slice(0, -2).join("\n");
                if (failed === "failed yes") {
                    throw new Error(answer);
                }
                return answer;
            }
            await new Promise((resolve) => setTimeout(resolve, 20));
        }
        throw new Error("DEEPLINE did not answer");
    }

    // programRun runs a command line of cx and answers with its output and the
    // numbers for a score, see cx-command.js.
    async function programRun(command) {
        program = cxCommand.start(desktop, command.directory, command.command);
        const {text, outputs} = await program.ended.finally(() => { program = null; });
        return {
            text: "exit status " + outputs.output_exit_status_code + ", compile errors " + outputs.output_compile_error_count +
                ", " + outputs.output_elapsed_milliseconds + " ms\n" + text + "\n" + cxCommand.stopText(outputs.output_stop_reason),
            outputs,
        };
    }

    // secretsHide takes the secret key of SKYCHAT out of a text, also when a
    // window shows it on more than one line.
    function secretsHide(text) {
        let names = [];
        try {
            names = jsfs.sync.readdir(secretFolder);
        } catch {
            // SKYCHAT has no key yet.
        }
        for (const name of names) {
            for (const secret of fileText(secretFolder + "/" + name).match(/[0-9a-fA-F]{32,}/g) || []) {
                text = text.replace(new RegExp([...secret].join("\\s*"), "gi"), "(secret key hidden)");
            }
        }
        return text;
    }

    const desktop = {
        home,
        foldersRefused: [secretFolder, linkFolder, termLinkFolder],
        applications: ["terminal", "files", "pulse", "trace", "beveldesk", "about", "skychat", "editor"],
        applicationsWithPath: [],
        control: (command) => (command.operation === "program_run" ? programRun(command) : windowControl(command)),
        stop: () => program?.stop("user"),
        secretsHide,
    };
    agentTerminal.desktopSet(desktop);
    globalThis.osDesktop = desktop;
    // The browser tests use the same commands.
    globalThis.osControl = windowControl;

    // The window AGENT of DEEPLINE shows the terminal of cx-tui, see
    // src/cxosagent.
    const viewPath = linkFolder + "/view.txt";
    const actionPath = linkFolder + "/action.txt";
    const actionMillisecondsBetween = 100;

    // viewWrite writes the terminal for AgentViewApplyFon, the open line before
    // the others. The font of DEEPLINE has only the ASCII characters.
    function viewWrite() {
        const view = agentTerminal.view();
        const lineTexts = view.lines.map(({style, text}) => style + " " + text.replace(/\t/g, "    "));
        const openLineText = lineTexts.pop();
        jsfs.mkdirp(linkFolder);
        jsfs.writeFile(viewPath, ["running " + (view.running ? "yes" : "no"),
            "backend " + (view.backend === "" ? "stand-in model, fixed steps only" : "model at " + view.backend),
            "first " + view.lineFirst, openLineText, ...lineTexts].join("\n").replace(/[^\x20-\x7e\n]/gu, "?") + "\n");
    }

    // viewWriteSoon writes once for all the changes of a short time, and at once
    // when cx-tui starts or stops to work, so that Enter is taken without delay.
    let viewWriteTimer = 0;
    let runningWritten = null;
    function viewWriteSoon() {
        if (agentTerminal.view().running !== runningWritten) {
            runningWritten = agentTerminal.view().running;
            clearTimeout(viewWriteTimer);
            viewWriteTimer = 0;
            viewWrite();
            return;
        }
        viewWriteTimer ||= setTimeout(() => {
            viewWriteTimer = 0;
            viewWrite();
        }, actionMillisecondsBetween / 2);
    }

    // actionRead does what the user asked for in the window AGENT.
    let actionNumber = 0;
    function actionRead() {
        const [number, action, line, end] = fileText(actionPath).split("\n");
        if (end !== "end" || number === "number " + actionNumber) {
            return;
        }
        actionNumber = Number(number.slice("number ".length));
        switch (action) {
        case "action start":
            agentTerminal.start();
            break;
        case "action line":
            agentTerminal.lineEnter(line.slice("line ".length));
            break;
        case "action example":
            agentTerminal.exampleStart();
            break;
        case "action model":
            agentSettingForm.open(() => {
                viewWrite();
                agentTerminal.backendApply();
            });
            break;
        case "action stop":
            agentTerminal.stop();
            break;
        case "action clear":
            agentTerminal.clear();
            break;
        }
    }

    agentTerminal.changeListen(viewWriteSoon);
    viewWrite();
    setInterval(actionRead, actionMillisecondsBetween);
})();
