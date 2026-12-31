// agentDesktopLink answers the calls of the desktop tool. The agent writes each
// call to request.json in a folder and waits for the answer in answer.json.
(function () {
    "use strict";

    const requestPollMilliseconds = 30;

    // requestClear removes a call of an earlier run before the agent starts.
    function requestClear(folder) {
        jsfs.mkdirp(folder);
        jsfs.writeFile(folder + "/request.json", "");
    }

    function requestRead(folder) {
        try {
            return JSON.parse(new TextDecoder().decode(jsfs.readFile(folder + "/request.json")));
        } catch {
            // No request yet, or one that is not written to its end.
            return null;
        }
    }

    // serve answers one call after the other while run.active() is true.
    // run.task() is the task of agentControl.run, run.titleAdd(title) hears of
    // each call, and run.resultAdd(text, outputs) returns whether to answer it.
    async function serve(folder, desktop, run) {
        let answered = 0;
        while (run.active()) {
            const request = requestRead(folder);
            if (request === null || request.number !== answered + 1) {
                await new Promise((resolve) => setTimeout(resolve, requestPollMilliseconds));
                continue;
            }
            const {text, outputs} = await agentControl.run(desktop, run.task(), request.input, run.titleAdd);
            if (!run.resultAdd(text, outputs)) {
                return;
            }
            answered++;
            jsfs.writeFile(folder + "/answer.json", JSON.stringify({number: answered, text, ...outputs}));
        }
    }

    globalThis.agentDesktopLink = {requestClear, serve};
})();
