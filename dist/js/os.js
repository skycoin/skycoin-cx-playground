// The DEEPLINE page runs the CX program in examples/cxos on a canvas that
// fills the page. Its sources and the files of its home folder go into
// bottle's filesystem at /home/cx, where the file browser and the console
// of the desktop find them. What the program prints goes to #log, which the
// browser tests read.

const $ = (id) => document.getElementById(id);
const loader = $("loader");
const log = $("log");

proc.registerURL("/bin/cx", "cx.wasm");
jsfs.mkdirp("/home/cx");
dmsgBridge.serversServe(dmsgBridge.serversPublic);
skychatService.serve();
const env = {PATH: "/bin", HOME: "/home/cx", USER: "cx", CXPATH: "/home/cx/deepline"};

// Pass editor, terminal, and F1-F7 pane shortcuts directly to cx.wasm instead of letting the browser intercept them.
$("cxfx-canvas").addEventListener("keydown", (event) => {
    const isCtrlOrMeta = event.ctrlKey || event.metaKey;
    const isEditorChord = isCtrlOrMeta && [
        "KeyS", "KeyO", "KeyP", "KeyL", "KeyU", "KeyB", "KeyF", "KeyG",
        "KeyZ", "KeyY", "KeyK", "KeyN", "KeyW", "KeyA", "Slash"
    ].includes(event.code);
    const isPaneFnKey = ["F1", "F2", "F3", "F4", "F5", "F6", "F7"].includes(event.code);
    if (isEditorChord || isPaneFnKey || event.code === "Tab") {
        event.preventDefault();
    }
});

// The canvas is the size of the page, kept within what the program draws
// at a good frame rate.
const width = Math.max(800, Math.min(1600, window.innerWidth));
const height = Math.max(560, Math.min(1000, window.innerHeight));

async function fetchJSON(url) {
    const r = await fetch(url);
    return r.json();
}

// filesRestore turns on the store in IndexedDB, so what the user writes under
// /home/cx is there after a reload. The program and the list of dmsg servers
// come new with each visit.
async function filesRestore() {
    const excluded = ["/bin", "/dev", "/tmp", "/home/cx/deepline", dmsgBridge.listPath];
    try {
        await jsfs.persist.enable("cx-os", {
            exclude: (path) => excluded.some((e) => path === e || path.startsWith(e + "/")),
        });
    } catch (e) {
        console.warn("DEEPLINE cannot keep files, they are lost on a reload: " + e);
    }
}

function fileExists(path) {
    try {
        return jsfs.readFile(path) !== null;
    } catch {
        return false;
    }
}

// filesCopy writes the program to /home/cx/deepline, its packages to src/ in
// there, where cx resolves imports, and the files under
// home/ of the example to /home/cx, unless the user has a file of that name.
async function filesCopy() {
    const [sources, assets] = await Promise.all([
        fetchJSON("examples/cxos/index.json"), fetchJSON("examples/cxos/assets.json")]);
    jsfs.mkdirp("/home/cx/deepline");
    const paths = [];
    await Promise.all(sources.map(async (name) => {
        const text = await (await fetch("examples/cxos/" + name)).text();
        const target = "/home/cx/deepline/" + name;
        jsfs.mkdirp(target.split("/").slice(0, -1).join("/"));
        jsfs.writeFile(target, text);
        // cx reads the files of a package itself.
        if (!name.includes("/")) {
            paths.push(target);
        }
    }));
    await Promise.all(assets.filter((a) => a.startsWith("home/")).map(async (name) => {
        const target = "/home/cx/" + name.slice("home/".length);
        if (fileExists(target)) {
            return;
        }
        const bytes = new Uint8Array(await (await fetch("examples/cxos/" + name)).arrayBuffer());
        jsfs.mkdirp(target.split("/").slice(0, -1).join("/"));
        jsfs.writeFile(target, bytes);
    }));
    return paths.sort();
}

async function boot() {
    await filesRestore();
    const paths = await filesCopy();
    const canvas = $("cxfx-canvas");
    canvas.style.width = width + "px";
    canvas.style.height = height + "px";
    globalThis.cxfxCanvas = canvas;
    clipboard.pasteServe(canvas);
    const dec = new TextDecoder();
    const sink = (b) => {
        const text = dec.decode(b, {stream: true});
        log.textContent += text;
        clipboard.outputRead(text);
        if (!loader.hidden && log.textContent.includes("boot ")) {
            loader.hidden = true;
        }
    };
    // cx warns on stderr about its tables growing. Only errors go to #log.
    const errorDecoder = new TextDecoder();
    const errorSink = (b) => {
        const text = errorDecoder.decode(b, {stream: true});
        console.warn(text);
        if (text.includes("error")) {
            log.textContent += text;
        }
    };
    // os.html?record prints each event in #log, in the form that the program
    // argument replay reads.
    const recording = new URLSearchParams(location.search).has("record") ? ["++record"] : [];
    const h = proc.spawn({
        argv: ["cx", "--file-system=os", "--enable=file,clock,graphics,net", ...paths, "++" + width, "++" + height, ...recording],
        env, cwd: "/home/cx", stdout: sink, stderr: errorSink,
    });
    const code = await h.exited;
    loader.hidden = false;
    const errors = log.textContent.split("\n").filter((l) => l.includes("error")).join("\n");
    loader.textContent = "DEEPLINE ended, exit status " + code + ".\n" + errors + "\n";
    for (const [href, text] of [["os.html", "start again"], ["index.html", "playground"]]) {
        const a = document.createElement("a");
        a.href = href;
        a.textContent = text;
        loader.append(a, "  ");
    }
    window.cxosExit = code;
}

boot().catch((e) => {
    loader.textContent = "DEEPLINE could not start: " + e;
});
