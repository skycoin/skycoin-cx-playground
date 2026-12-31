// agentWindow draws the talk with the agent in an element: the tasks, each
// call of the desktop tool with its answer, an input line and a stop button.
// The workstation shows it in a window.
(function () {
    "use strict";

    const colors = {user: "#9fe8ff", agent: "#e6e9f0", tool: "#e0c070", result: "#8a93a8", note: "#8a93a8", error: "#ff9aa8"};
    const signs = {user: "> ", agent: "", tool: "\u2192 ", result: "  ", note: "", error: "Error: "};
    const buttonStyle = "padding:4px 12px;font:inherit;color:inherit;background:#343a52;border:1px solid #6a7290;border-radius:3px;cursor:pointer";

    function elementAdd(parent, tag, className, style) {
        const element = document.createElement(tag);
        element.className = className;
        element.style.cssText = style;
        parent.append(element);
        return element;
    }

    function buttonAdd(parent, className, text, onClick) {
        const button = elementAdd(parent, "button", className, buttonStyle);
        button.type = "button";
        button.textContent = text;
        button.onclick = onClick;
        return button;
    }

    // mount draws in element until it leaves the page.
    function mount(element) {
        const box = elementAdd(element, "div", "agent-window", "display:flex;flex-direction:column;gap:8px;box-sizing:border-box;height:100%;padding:10px;background:#1d2030;color:#e6e9f0;font:13px/1.5 ui-monospace,monospace");
        const top = elementAdd(box, "div", "agent-top", "display:flex;gap:8px;align-items:center");
        const backend = elementAdd(top, "span", "agent-backend", "flex:1;color:#8a93a8");
        buttonAdd(top, "agent-example", "Example", () => agentService.exampleStart());
        buttonAdd(top, "agent-model", "Model...", () => agentSettingForm.open(draw));
        buttonAdd(top, "agent-clear", "Clear", () => agentService.clear());
        const talk = elementAdd(box, "div", "agent-talk", "flex:1;min-height:0;overflow:auto;padding:8px;background:#11131c;white-space:pre-wrap;overflow-wrap:anywhere;user-select:text");
        const failedRequest = buttonAdd(box, "agent-failed-request-repeat", "Send the failed request again", () => agentService.failedRequestRepeat());
        failedRequest.style.alignSelf = "start";
        const form = elementAdd(box, "form", "agent-form", "display:flex;gap:8px");
        const input = elementAdd(form, "input", "agent-input", "flex:1;min-width:0;padding:5px 8px;font:inherit;color:inherit;background:#11131c;border:1px solid #6a7290;border-radius:3px");
        input.placeholder = "Give the agent a task";
        const send = elementAdd(form, "button", "agent-send", buttonStyle);
        send.textContent = "Send";
        const stop = buttonAdd(form, "agent-stop", "Stop", () => agentService.stop());

        function draw() {
            if (!box.isConnected) {
                agentService.changeUnlisten(draw);
                return;
            }
            const view = agentService.view();
            backend.textContent = view.backend === "" ? "stand-in model, fixed steps only" : "model at " + view.backend;
            top.querySelector(".agent-example").disabled = view.running;
            send.disabled = view.running;
            failedRequest.hidden = !view.failedRequest;
            stop.disabled = !view.running;
            stop.style.opacity = view.running ? "1" : "0.5";
            const atEnd = talk.scrollHeight - talk.scrollTop - talk.clientHeight < 40;
            talk.replaceChildren(...view.talk.map(({kind, text}) => {
                const line = document.createElement("div");
                line.dataset.kind = kind;
                line.style.color = colors[kind];
                line.textContent = signs[kind] + text;
                return line;
            }));
            if (view.talk.length === 0) {
                talk.textContent = "The agent can open, move and close windows, read and write your files here and run programs. " +
                    "It asks before it writes a file or runs a program.\n\nPress Example to see it work without a model.";
            }
            if (atEnd) {
                talk.scrollTop = talk.scrollHeight;
            }
        }
        form.onsubmit = (event) => {
            event.preventDefault();
            if (!agentService.view().running && input.value.trim() !== "") {
                agentService.start(input.value);
                input.value = "";
            }
        };
        agentService.changeListen(draw);
        // The element may be on the page only after this call.
        setTimeout(draw, 0);
    }

    globalThis.agentWindowMount = mount;
})();
