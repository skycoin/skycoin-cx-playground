// agentControl takes the calls of the desktop tool of the agent. What the
// model sent is not trusted. Only known operations with checked fields reach
// the desktop, and a write or a program first asks the user.
(function () {
    "use strict";

    const textSizeMax = 16 * 1024;

    // pathCheck returns the full path of a file below the home folder, or
    // throws. Folders with secrets are refused.
    function pathCheck(desktop, path) {
        const parts = [];
        const full = path.startsWith("~/") ? desktop.home + path.slice(1) : path.startsWith("/") ? path : desktop.home + "/" + path;
        if (/[\u0000-\u001f]/.test(full)) {
            throw new Error("the path holds a control character");
        }
        for (const part of full.split("/")) {
            if (part === "..") {
                parts.pop();
            } else if (part !== "" && part !== ".") {
                parts.push(part);
            }
        }
        const checked = "/" + parts.join("/");
        const inside = (folder) => checked === folder || checked.startsWith(folder + "/");
        if (!inside(desktop.home)) {
            throw new Error("the path is not below the home folder " + desktop.home);
        }
        if (desktop.foldersRefused.some(inside)) {
            throw new Error("programs and the agent may not use this folder");
        }
        // A link could lead out of the home folder.
        for (let end = 2; end <= parts.length; end++) {
            let linked = false;
            try {
                linked = jsfs.sync.lstat("/" + parts.slice(0, end).join("/")).isSymbolicLink();
            } catch {
                break;
            }
            if (linked) {
                throw new Error("the path goes through a link");
            }
        }
        return checked;
    }

    function textField(input, field) {
        if (typeof input[field] !== "string" || input[field] === "") {
            throw new Error("the operation needs " + field);
        }
        return input[field];
    }

    // nameField is a text of one line, as a name has.
    function nameField(input, field) {
        const text = textField(input, field);
        if (text.length > 100 || /[\u0000-\u001f]/.test(text)) {
            throw new Error(field + " is no name");
        }
        return text;
    }

    function numberField(input, field) {
        if (!Number.isInteger(input[field]) || Math.abs(input[field]) > 100000) {
            throw new Error("the operation needs " + field + ", a whole number");
        }
        return input[field];
    }

    // commandMake builds the command for the desktop from the fields that the
    // operation takes, and leaves out all others.
    function commandMake(desktop, input) {
        const operation = input.operation;
        switch (operation) {
        case "window_list":
            return {operation};
        case "window_open": {
            const application = textField(input, "application");
            if (!desktop.applications.includes(application)) {
                throw new Error("the applications are " + desktop.applications.join(", "));
            }
            const command = {operation, application};
            if (typeof input.path === "string" && input.path !== "") {
                if (!desktop.applicationsWithPath.includes(application)) {
                    throw new Error(application + " takes no path");
                }
                command.argument = pathCheck(desktop, input.path);
            }
            return command;
        }
        case "window_close":
        case "window_focus":
        case "screen_text":
            return {operation, window: nameField(input, "window")};
        case "window_move":
            return {operation, window: nameField(input, "window"), x: numberField(input, "x"), y: numberField(input, "y")};
        case "file_list":
            return {operation, path: pathCheck(desktop, input.path || "")};
        case "file_read":
            return {operation, path: pathCheck(desktop, textField(input, "path"))};
        case "file_write":
            if (typeof input.content !== "string") {
                throw new Error("the operation needs content");
            }
            return {operation, path: pathCheck(desktop, textField(input, "path")), content: input.content};
        case "program_run":
            return {operation, command: textField(input, "command"), directory: desktop.home};
        }
        throw new Error("there is no operation " + operation);
    }

    // fileRun does an operation on files, which is the same on each desktop.
    function fileRun(command) {
        const {operation, path} = command;
        if (operation === "file_list") {
            const names = jsfs.sync.readdir(path).map((name) => {
                const stat = jsfs.sync.stat(path + "/" + name);
                return stat.isDirectory() ? name + "/" : name + " " + stat.size + " bytes";
            });
            return names.length === 0 ? "the folder is empty" : names.sort().join("\n");
        }
        if (operation === "file_read") {
            const bytes = jsfs.readFile(path);
            if (bytes === null) {
                throw new Error("there is no file " + path);
            }
            return new TextDecoder().decode(bytes);
        }
        jsfs.mkdirp(path.slice(0, path.lastIndexOf("/")));
        jsfs.writeFile(path, command.content);
        return "wrote " + path;
    }

    // question is what the user is asked, null for a command that only looks
    // or changes a window.
    function question(command) {
        if (command.operation === "file_write") {
            let present = null;
            try {
                present = jsfs.readFile(command.path);
            } catch {
                // A new file.
            }
            return {
                title: present === null ? "The agent wants to write a new file: " + command.path
                    : "The agent wants to replace your file: " + command.path + " (" + present.length + " bytes)",
                content: command.content,
            };
        }
        if (command.operation === "program_run") {
            return {title: "The agent wants to run a program in " + command.directory, content: command.command};
        }
        return null;
    }

    // titleMake is the line of the talk that shows the call.
    function titleMake(command) {
        const words = [command.operation.replace("_", " ")];
        for (const field of ["application", "window", "x", "y", "argument", "path", "command"]) {
            if (command[field] !== undefined) {
                words.push(command[field]);
            }
        }
        return words.join(" ");
    }

    // run does one call. task.allowAll and task.stopped belong to the task.
    // onTitle gets the line of the talk before the call runs. The answer is
    // {text, outputs}, where outputs are the numbers of a program that ran.
    async function run(desktop, task, input, onTitle) {
        let text;
        let outputs = {};
        try {
            if (input === null || typeof input !== "object") {
                throw new Error("the input is no object");
            }
            const command = commandMake(desktop, input);
            onTitle(titleMake(command));
            const asked = question(command);
            if (asked && !task.allowAll) {
                const answer = await agentPermission.ask(asked.title, asked.content);
                task.allowAll = answer === "always";
                if (answer === "no") {
                    throw new Error("the user refused this");
                }
            }
            if (task.stopped) {
                throw new Error("the user stopped the task");
            }
            const answer = command.operation.startsWith("file_") ? fileRun(command) : await desktop.control(command);
            text = String(answer.text ?? answer);
            outputs = answer.outputs || {};
        } catch (error) {
            text = "Error: " + error.message;
        }
        text = desktop.secretsHide ? desktop.secretsHide(text) : text;
        if (text.length > textSizeMax) {
            text = text.slice(0, textSizeMax) + "\n(cut, the text has " + text.length + " characters)";
        }
        return {text, outputs};
    }

    globalThis.agentControl = {pathCheck, run};
})();
