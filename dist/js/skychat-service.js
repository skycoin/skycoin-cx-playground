// skychatService runs the chat program in examples/cxosskychatservice, a dmsg
// client in CX, as a cx process in a Worker. One handshake takes seconds of
// computation, which would stop the picture if the page did it. The Skychat
// window of DEEPLINE talks to the program on a port of 127.0.0.1.
(function () {
    "use strict";

    // SkychatLinkPort of the package cxosskychatlink.
    const port = 30070;
    const folder = "/home/cx/deepline/";

    const service = {
        // dmsg_discovery in deployment/services-config.json of skycoin/skywire.
        discoveryPublicKey: "022e607e0914d6e7ccda7587f95790c09e126bbd506cc476a1eda852325aadd1aa",
        // The process while it runs, for the tests.
        process: null,
        serve,
    };
    let filesCopied = null;

    // filesCopy writes the program and the packages of skywire-cx it imports
    // beside those of DEEPLINE. It returns the files of the program itself.
    async function filesCopy() {
        const base = "examples/cxosskychatservice/";
        const names = await (await fetch(base + "index.json")).json();
        await Promise.all(names.map(async (name) => {
            const answer = await fetch(base + name);
            if (!answer.ok) {
                throw new Error(name + ": " + answer.status);
            }
            const target = folder + (name.startsWith("src/") ? "" : "skychatservice/") + name;
            jsfs.mkdirp(target.slice(0, target.lastIndexOf("/")));
            jsfs.writeFile(target, await answer.text());
        }));
        return names.filter((name) => !name.includes("/")).sort().map((name) => folder + "skychatservice/" + name);
    }

    // run starts the program and returns when it has ended.
    async function run(onListen) {
        if (!globalThis.crossOriginIsolated) {
            throw new Error("the page is not cross-origin isolated, so it cannot start a Worker with a filesystem");
        }
        filesCopied = filesCopied || filesCopy();
        let files;
        try {
            files = await filesCopied;
        } catch (error) {
            filesCopied = null;
            throw error;
        }
        const channelName = "vnet " + crypto.randomUUID();
        const link = vnetLink(channelName, "page", (portListening) => onListen(portListening, link));
        const scripts = ["wasm_exec.js", "vnet.js", "js/vnet-link.js"].map((name) => new URL(name, document.baseURI).href);
        const loader = URL.createObjectURL(new Blob([
            "importScripts(..." + JSON.stringify(scripts) + ");\n",
            "vnetLink(" + JSON.stringify(channelName) + ", \"worker\");\n",
        ], {type: "text/javascript"}));
        proc.assets.wasmExecGo = loader;
        const decoder = new TextDecoder();
        const output = (bytes) => {
            const text = decoder.decode(bytes, {stream: true});
            console.info("skychat: " + text);
            // A new key must not be lost when the page closes at once.
            if (text.includes("identity created")) {
                jsfs.persist.flush();
            }
        };
        service.process = proc.spawnWorker({
            argv: ["cx", "--file-system=os", "--enable=cipher,net,clock,file", ...files, "++" + service.discoveryPublicKey],
            env: {PATH: "/bin", HOME: "/home/cx", USER: "cx", CXPATH: "/home/cx/deepline"},
            cwd: "/home/cx", stdout: output, stderr: output,
        });
        const code = await service.process.exited;
        service.process = null;
        link.close();
        URL.revokeObjectURL(loader);
        throw new Error("the program ended with status " + code);
    }

    // serve waits for the first connection to the port and starts the program,
    // which gets the connections when it listens on the port itself. When it
    // ends, the page waits for the next connection.
    function serve() {
        const waiting = [];
        let started = false;
        const onListen = (portListening, link) => {
            if (portListening === port) {
                vnet.unlisten(port);
                waiting.splice(0).forEach((connection) => link.connectionForward(connection, port));
            }
        };
        vnet.listen(port, (connection) => {
            waiting.push(connection);
            if (started) {
                return;
            }
            started = true;
            run(onListen).catch((error) => {
                console.error("skychat: " + error.message);
                vnet.unlisten(port);
                waiting.forEach((left) => vnet.close(left, "b"));
                serve();
            });
        });
    }

    globalThis.skychatService = service;
})();
