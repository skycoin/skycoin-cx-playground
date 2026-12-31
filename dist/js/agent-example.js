// agentExample is the example task of the agent. A model gets it in words, and
// the stand-in model also gets the calls of the desktop tool in each step.
(function () {
    "use strict";

    const request = "Open a terminal and move it. Write a small CX program and run it. Then close the terminal.";
    const program = 'package main\n\nimport "sys/string"\n\nfunc main() {\n\tstring.PrintLine("Hello from the agent")\n}\n';
    const steps = [
        [{operation: "window_open", application: "terminal"}],
        [{operation: "window_move", window: "terminal", x: 120, y: 160}, {operation: "window_list"}],
        [{operation: "file_write", path: "agent-hello.cx", content: program}],
        [{operation: "program_run", command: "cx agent-hello.cx"}],
        [{operation: "screen_text", window: "terminal"}],
        [{operation: "window_close", window: "terminal"}],
    ];
    const answer = "This was an example with fixed steps, no model was asked. The lines above show each step.";
    const standInAnswer = "No model backend is set, so a stand-in answered, which understands no text. " +
        "Start the example task, or set a backend to talk with a model.";

    // taskText is the example as the model behind backend gets it.
    function taskText(backend) {
        if (backend !== "") {
            return request;
        }
        return request + "\n" + [...steps.map((inputs) => inputs.map((input) => "[[tool desktop " + JSON.stringify(input) + "]]").join(" ")),
            "[[say " + answer + "]]"].join("[[then]]");
    }

    // standInText lets the stand-in model say that it is none, unless text
    // already has steps for it.
    function standInText(text) {
        return text.includes("[[") ? text : text + "\n[[say " + standInAnswer + "]]";
    }

    globalThis.agentExample = {request, taskText, standInText};
})();
