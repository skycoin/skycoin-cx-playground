// osTerm runs the cx command lines of TERM. TERM writes a command to the input
// file. The page writes the output file, and TERM removes it once read, so a
// new part never replaces one that TERM has not shown. See src/cxosterm.
(function () {
    "use strict";

    const folder = osDesktop.home + "/deepline/term-link";
    const inputPath = folder + "/input_cx_command.txt";
    const outputPath = folder + "/output_cx_command.txt";
    const pollMilliseconds = 50;
    // TERM keeps 256 to 512 lines, and adds this many in a frame with ease.
    const linesWaitingMax = 256;
    const linesInPartMax = 32;
    const lineCharactersMax = 1024;

    let lastNumber = 0;
    // The command of TERM until its last part is written.
    let running = null;

    function fileText(path) {
        try {
            const bytes = jsfs.readFile(path);
            return bytes === null ? null : new TextDecoder().decode(bytes);
        } catch {
            return null;
        }
    }

    // lineShown leaves out colors. The font of DEEPLINE has only ASCII.
    function lineShown(line) {
        return line.replace(/\x1b\[[0-9;]*m/g, "").replace(/\t/g, "    ").replace(/\r/g, "").replace(/[^\x20-\x7e]/gu, "?");
    }

    function lineAdd(command, kind, line) {
        const shown = lineShown(line);
        for (let start = 0; start === 0 || start < shown.length; start += lineCharactersMax) {
            command.lines.push("output_" + kind + " " + shown.slice(start, start + lineCharactersMax));
            if (command.lines.length > linesWaitingMax) {
                command.lines.shift();
                command.linesLeftOutCount++;
            }
        }
    }

    // outputAdd adds the whole lines of a text, and keeps the rest.
    function outputAdd(command, kind, text) {
        const lines = (command.lineStarts[kind] + text).split("\n");
        command.lineStarts[kind] = lines.pop();
        lines.forEach((line) => lineAdd(command, kind, line));
    }

    async function commandStart(number, folderText, commandText) {
        const command = {number, lines: [], linesLeftOutCount: 0, lineStarts: {text: "", error: ""}, program: null, outputs: null};
        running = command;
        try {
            command.program = cxCommand.start(osDesktop, osDesktop.home + (folderText === "" ? "" : "/" + folderText), commandText,
                (kind, text) => outputAdd(command, kind, text));
            const {outputs} = await command.program.ended;
            for (const kind of ["text", "error"]) {
                if (command.lineStarts[kind] !== "") {
                    lineAdd(command, kind, command.lineStarts[kind]);
                }
            }
            if (outputs.output_stop_reason !== "") {
                lineAdd(command, "note", cxCommand.stopText(outputs.output_stop_reason));
            }
            command.outputs = outputs;
        } catch (error) {
            // A command that did not run has no exit status.
            lineAdd(command, "error", "cx: " + error.message);
            command.outputs = {};
        }
    }

    function inputRead() {
        const lines = (fileText(inputPath) || "").split("\n");
        const field = (name) => (lines.find((line) => line.startsWith(name + " ")) || "").slice(name.length + 1);
        const number = Number(field("input_number"));
        if (lines.at(-2) !== "end") {
            return;
        }
        if (field("input_operation") === "stop" && running?.number === number) {
            running.program?.stop("user");
        } else if (number !== lastNumber && running === null) {
            lastNumber = number;
            if (field("input_operation") === "stop") {
                // The stop came before the page read the start.
                running = {number, lines: ["output_note stopped"], linesLeftOutCount: 0, outputs: {}};
            } else {
                commandStart(number, field("input_folder"), field("input_command"));
            }
        }
    }

    function outputWrite() {
        if (running === null || (running.lines.length === 0 && running.outputs === null) || fileText(outputPath) !== null) {
            return;
        }
        if (running.linesLeftOutCount > 0) {
            running.lines.unshift("output_note (" + running.linesLeftOutCount + " lines left out)");
            running.linesLeftOutCount = 0;
        }
        const lines = running.lines.splice(0, linesInPartMax);
        const ended = running.outputs !== null && running.lines.length === 0;
        const outputs = ended ? Object.entries(running.outputs).map(([name, value]) => name + " " + value) : [];
        jsfs.writeFile(outputPath, ["output_number " + running.number, "output_ended " + (ended ? "yes" : "no"),
            ...outputs, ...lines, "end"].join("\n") + "\n");
        if (ended) {
            running = null;
        }
    }

    jsfs.mkdirp(folder);
    setInterval(() => {
        inputRead();
        outputWrite();
    }, pollMilliseconds);
})();
