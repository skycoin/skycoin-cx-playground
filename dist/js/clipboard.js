// clipboard joins the canvas of a CX program to the clipboard of the browser,
// which glfw in CX does not reach. A paste arrives as key presses, and the
// program copies a text by printing the line "clipboard TEXT".
(function () {
    "use strict";

    const signs = {
        " ": "Space", "-": "Minus", "=": "Equal", "[": "BracketLeft", "]": "BracketRight",
        "\\": "Backslash", ";": "Semicolon", "'": "Quote", ",": "Comma", ".": "Period", "/": "Slash",
    };
    const signsShifted = {
        "_": "Minus", "+": "Equal", "{": "BracketLeft", "}": "BracketRight", "|": "Backslash",
        ":": "Semicolon", "\"": "Quote", "<": "Comma", ">": "Period", "?": "Slash",
    };
    const digitsShifted = ")!@#$%^&*(";

    // keyOf returns the key of the US layout that types a character. It has
    // none for the backquote, which opens the APPS menu.
    function keyOf(character) {
        if (/[a-z]/i.test(character)) {
            return {code: "Key" + character.toUpperCase(), shiftKey: character !== character.toLowerCase()};
        }
        if (/[0-9]/.test(character)) {
            return {code: "Digit" + character, shiftKey: false};
        }
        if (digitsShifted.includes(character)) {
            return {code: "Digit" + digitsShifted.indexOf(character), shiftKey: true};
        }
        if (signs[character]) {
            return {code: signs[character], shiftKey: false};
        }
        return signsShifted[character] ? {code: signsShifted[character], shiftKey: true} : null;
    }

    // pasteServe types what the user pastes. A new line becomes a space, so
    // that a paste never sends anything by itself.
    function pasteServe(canvas) {
        let keys = [];
        // DEEPLINE takes 256 events in a tick, so a long text takes some frames.
        const type = () => {
            for (const {character, key} of keys.splice(0, 100)) {
                const options = {...key, key: character, bubbles: true, cancelable: true};
                canvas.dispatchEvent(new KeyboardEvent("keydown", options));
                canvas.dispatchEvent(new KeyboardEvent("keyup", options));
            }
            if (keys.length > 0) {
                requestAnimationFrame(type);
            }
        };
        document.addEventListener("paste", (event) => {
            const text = event.clipboardData.getData("text/plain").trim().replace(/\s+/g, " ").slice(0, 1000);
            event.preventDefault();
            keys = [...text].map((character) => ({character, key: keyOf(character)})).filter(({key}) => key);
            type();
        });
    }

    // outputRead copies the texts of the "clipboard" lines in a program's output.
    function outputRead(text) {
        for (const line of text.matchAll(/^clipboard (.+)$/gm)) {
            navigator.clipboard.writeText(line[1]).catch((error) => console.warn("clipboard: " + error.message));
        }
    }

    globalThis.clipboard = {pasteServe, outputRead};
})();
