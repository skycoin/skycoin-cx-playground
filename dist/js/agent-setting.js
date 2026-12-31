// agentSetting keeps where the agent sends its model requests. Both desktops
// are pages of one web address, so they share it. It is only an address. The
// key of the model stays in the backend, and no page has a field for it.
(function () {
    "use strict";

    const storageKey = "cx-agent-backend";
    const loopbackNames = ["127.0.0.1", "localhost", "[::1]"];

    // backendCheck returns the address to use, or why text is refused. Only a
    // backend on the same computer is taken, as a remote one needs a token.
    function backendCheck(text) {
        const entered = text.trim();
        if (entered === "") {
            return {address: "", error: ""};
        }
        const refuse = (error) => ({address: "", error});
        let url;
        try {
            url = new URL(entered);
        } catch {
            return refuse("This is no address. Example: http://127.0.0.1:18080");
        }
        if (url.protocol !== "http:" || !loopbackNames.includes(url.hostname)) {
            return refuse("The backend must run on this computer. Example: http://127.0.0.1:18080");
        }
        if (url.username || url.password || url.search || url.hash || url.pathname !== "/") {
            return refuse("Enter only http://, the host and the port. A key belongs in the backend, never here.");
        }
        return {address: url.origin, error: ""};
    }

    // backendRead returns the address, empty when the stand-in model answers.
    function backendRead() {
        try {
            return backendCheck(localStorage.getItem(storageKey) || "").address;
        } catch {
            return "";
        }
    }

    // backendWrite keeps the address in text, or forgets it when text is
    // empty. It returns why it did not, empty when it did. A refused text is
    // kept nowhere, since it may hold a key.
    function backendWrite(text) {
        const {address, error} = backendCheck(text);
        if (error) {
            return error;
        }
        try {
            if (address === "") {
                localStorage.removeItem(storageKey);
            } else {
                localStorage.setItem(storageKey, address);
            }
        } catch {
            return "The browser does not let this page keep a setting.";
        }
        return "";
    }

    // backendReach fails when the page cannot reach the backend. The browser
    // may ask the user here, since it does not ask for a program in a Worker.
    async function backendReach(backend) {
        try {
            await fetch(backend);
        } catch {
            throw new Error("The backend " + backend + " does not answer. Is backendstore serve running there, with -allow-origin " + location.origin +
                "? The browser must also allow this page to reach this computer.");
        }
    }

    globalThis.agentSetting = {backendCheck, backendRead, backendWrite, backendReach};
})();
