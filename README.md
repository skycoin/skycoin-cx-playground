# CX Playground

The CX Playground runs programs in Skycoin's programming language, CX, in the
browser. Try it at https://skycoin.github.io/skycoin-cx-playground/

# In the browser

The page needs no server. `make site` builds it into `./_site`:

- `cx.wasm` is `web/cmd/cx`, the `cx` command of [skycoin-cx](https://github.com/skycoin/skycoin-cx)
  built for js/wasm with the `cxfx` tag, so `sys/gl` and `sys/glfw` draw with
  WebGL2. Under js/wasm cx keeps files on a ram disk by default, so `web/cmd/cx`
  adds `--file-system=os` to a run that names no backing, and programs read and
  write bottle's filesystem. Its version is pinned in web/go.mod.
- `jsfs.js`, `fsbridge.js`, `proc.js`, `vnet.js`, `coi-sw.js` and
  `coi-register.js` come from [bottle](https://github.com/0magnet/bottle), written out by `web/cmd/site`
  from the bottle version pinned in web/go.mod (currently commit b18528b).
- `wasm_exec.js` is copied from the Go toolchain that built `cx.wasm`.
- `cxcorefile.wasm` is `web/cmd/cxcorefile`, which runs the CX IR form: the
  serialized program that `cx build` appends to a file, with no parser. It is
  the `cx-core` of skycoin-cx for js/wasm, where a core cannot read its own
  file, so the file is its first argument. It links the core opcodes only.

Each run writes the editor contents to `/home/cx/main.cx` in bottle's in-memory
filesystem and starts `cx --enable=file,cipher,clock,random /home/cx/main.cx`
as a new bottle process. cx refuses a library the run does not enable. The CX
compiler keeps global state and exits the process on a compile error, so a
fresh process per run keeps runs apart. The process runs in a Worker, so a
program that never ends is stopped after 20 seconds or by the stop button.

"run with input" runs the program on the page thread instead, because the
stdin of a Worker process reads EOF. Each line typed into the input box goes
to the program's standard input, which CX `read()` returns. A program run
this way that never ends can be stopped only between two reads.

A Worker needs the page to be cross-origin isolated. GitHub Pages cannot send
the headers, so `coi-sw.js` adds them and the page reloads once on the first
visit. Without isolation the program runs on the page thread and an endless
loop cannot be stopped.

CX programs can use the `net` library in the browser only on loopback inside
one process: Go's js/wasm network is an in-memory one, and a browser gives a
page no TCP or UDP socket.

## OpenGL

The OpenGL group of the example list is `examples/opengl`, the OpenGL examples
of skycoin-cx. A program that imports `sys/gl`, `sys/glfw` or `sys/gltext` runs
with `--enable=graphics` and draws on the canvas under the output. The page
copies the textures of the folder to `/home/cx` first. Keys go to the canvas
while it has the focus, which it takes when the window opens and when it is
clicked. Key and mouse events reach the GLFW callbacks of the program.

A GL program runs on the page thread, not in a Worker. The canvas and its DOM
events are right there, and `glfw.SwapBuffers` waits for the next animation
frame, so the page keeps running between frames. A Worker would need the
canvas sent over as an OffscreenCanvas and every key and mouse event forwarded
by postMessage, which bottle does not do. A GL program that loops without
calling `glfw.SwapBuffers` holds the page. The stop button sends `cxfxclose`
to the canvas, which makes `glfw.ShouldClose` true, and kills the process if
it has not ended 2 seconds later.

Every example of the OpenGL group runs, `text.cx` included.

The Games group of the list holds the folders of `examples/games`, one folder
per game, ported from [skycoin/cx-games](https://github.com/skycoin/cx-games)
and kept in [skycoin-cx-games](https://github.com/skycoin/skycoin-cx-games).
A game has a `main.cx`, which the page loads into the editor, any number of
other `.cx` files, which cx compiles with it, and its assets, which the page
copies to `/home/cx` under the same relative paths. The site writes
`examples/games/index.json` and a `files.json` for each game. While a graphical
game has no focus the page shows a hint to click it, since keys reach the
canvas only then.

`chaosrack`, `mic-scope` and `camera-view` read the microphone or the camera
of the page through `sys/js`, which the page enables with `--enable=js` and
runs on the page thread. `chaosrack` is the Lorenz model of
[chaosrack](https://github.com/0magnet/chaosrack), kept in
[chaosrack-cx](https://github.com/0magnet/chaosrack-cx): drag to turn it,
drag a knob up or down to change sigma, rho, beta or the Takens delay, M for
the Takens embedding of the microphone and R to clear the trail.

`.github/workflows/pages.yml` builds the site and publishes it on every push
to main.

## DEEPLINE, a desktop written in CX

`os.html` runs DEEPLINE, a desktop of windows written in CX, from the files of
`examples/cxos`. The page copies the sources to `/home/cx/deepline` and the
files under `examples/cxos/home` to `/home/cx`, then runs cx with
`--enable=file,clock,graphics,net` on a canvas the size of the page. It has its own
page rather than an entry of the example list because it is a program of many
files that wants the whole page, and the list loads one file into the editor.

The desktop, its window manager, the 5 by 7 font, the icons and the world map
are CX. It draws with `sys/gl` on WebGL2. A call of the CX interpreter costs a
few microseconds in the browser, so each window draws its title bar, border and
content into its own framebuffer texture only when they change, and a frame
draws the textures as quads, with the few things that move each frame drawn on
top.

The program is in packages under `examples/cxos/src`, and only `main`, in
`examples/cxos`, calls all of them. The first number of a file name is its
package and the second its place in the package. A package imports only packages
with a lower number. An app adds a command, such as open or close, to an array
of `cxoswindow`, which runs the commands in its next update.

| App | Does |
| --- | --- |
| TERM | a console: `ls`, `cd`, `cat`, `write`, `mkdir`, `rm` over the files of the page, `open`, `new` for one more window of an app, `ps`, `scan`, `date`, `uptime` and `help`, `cx`, see [below](#cx-in-term), and `pedit` (`pedit check <path>`, `add-comment`, `replace-line`, `insert-after`, `list-ops`) |
| VAULT | a file browser with a preview of the selected file, which Enter or a second click opens in EDITOR |
| EDITOR | a text editor with a FOLDERS sidebar (Ctrl+B hides or shows it), up to 8 file tabs (click `x` to close, Ctrl+Tab for next), a right-side minimap with scrollbar, and keyword colors; collapsing the sidebar on a single file (or opening a file from VAULT) uses the plain single-file view. Ctrl+S saves, Ctrl+O opens a file, `*` marks unsaved text (including background tabs), and `new editor` in TERM opens one more window |
| CONTEXT | a viewer of the snapshot under `~/contexts`: the index of contexts, the PROJECTION of the selected context, its IMPORTS, a log and a violations file. It opens a context by id, such as `ctx-001`, or by package name |
| TEDIT | a terminal text editor (plain single-file buffer with a bottom shortcut bar): Ctrl+S saves, Ctrl+O opens, Ctrl+F finds, Ctrl+G goes to a line, Ctrl+Z undoes, Ctrl+K cuts and Ctrl+/ toggles a line comment |
| REPLAY | a viewer of the recordings under `~/replays`: the timeline of the events of the selected `.rec` file, the state hash, and a two-pass headless run of the recording that compares the final state with the recorded hash |
| PULSE | the frame rate, the work of each frame as a graph, surfaces and quads drawn, and the open apps |
| TRACE | a world map of relays: click relays to bounce a link through them, LINK, then DROP before the trace runs back to HOME |
| BEVELDESK | a demo of a grey bevelled 1990s style desktop with its own icons, task bar, Open App menu and windows: Sketch, a paint grid with a SAVE button, and This Machine |
| ABOUT | what DEEPLINE is and its keys |
| SKYCHAT | messages to a Skychat user of the skywire network by public key, with receipts |
| AGENT | the talk with an agent that controls this desktop, see [Agent](#agent) |

Files that TERM or Sketch write under `/home/cx` are kept in IndexedDB and are
there after a reload. `/home/cx/deepline`, the program itself, comes new with each
visit.

The APPS button of the task bar opens TERM, VAULT, PULSE, TRACE, BEVELDESK,
ABOUT, SKYCHAT, AGENT, EDITOR, CONTEXT, TEDIT and REPLAY, and RESTART
DEEPLINE starts the desktop again. F1 to F7 open the 7 quick buttons of the task
bar: TERM, EDITOR, TEDIT, VAULT, CONTEXT, REPLAY and AGENT. The `[AI]` button at
the right end of the task bar switches to the AI mode, where the focused
window fills the screen above the task bar and the other open windows keep
their places; the button then reads `[WIN]` and switches back to the floating
windows.

### cx in TERM

| Command | Does |
| --- | --- |
| `cx FILE.cx [++ARGUMENT ...]` | compiles and runs a program |
| `cx check FILE.cx` | compiles it, does not run it |
| `cx build -o FILE FILE.cx` | writes the compiled program to a file |
| `cxcorefile FILE [++ARGUMENT ...]` | runs that file |

Each may name several source files. TERM shows the output and the errors line by
line as they come, then a line such as `exit status 1, compile errors 3, 140 ms`.
Ctrl+C stops the program. It also stops after 60 seconds, or when it has printed a
million characters. A second program is refused while one runs.

The page runs the command in a Worker (`dist/js/cx-command.js`), so the desktop
goes on. The Worker gets the `cx.wasm` that runs the desktop, which is no new
download. `cxcorefile.wasm`, 2.2 MB compressed, is fetched when a built file first
runs. A built file is the program after a line of text in place of a core, some
kilobytes, because no core can read its own file in a browser.

No flag of cx is taken, so a program reaches no files, no clock and no network.
The files must be below the home folder and outside the folders of SKYCHAT and of
the links to the page. `cx build` replaces only a file that it made. `cx check`
does not notice a library that is not enabled, which ends a run with status 12.

TERM and the page talk through two files in `deepline/term-link`,
`input_cx_command.txt` and `output_cx_command.txt` (`dist/js/os-term.js`).

SKYCHAT shows your public key with a COPY button. Paste the key of the other
person, type a message and press Enter. The key is made at the first start and
kept in `/home/cx/skychat/secret-key.txt`. Anyone who can use this browser
profile, and any script of the same web address, can read that file. The last 64
messages are shown until the page is closed, none are stored.

The keys are `` ` `` for the APPS menu, Tab to focus the next window,
Escape to close the focused window and Ctrl with an arrow to move it. The
program prints a line for each window it opens, moves and closes, for each
command of TERM and the frame rate every 5 seconds, which the browser tests
read from `#log`.

`os.html?record` prints each key and mouse event, and each window that the agent
opens, closes or moves, to `#log` as a line `input TICK EVENT NUMBER NUMBER`.
These lines without `input ` are a recording. The program arguments
`++replay ++FILE` after the width and height run a recording with a fixed time
for each tick, draw nothing and print the state at the end.

# Browser tests

`make browser-test` builds the site and the cx-forth REPL page into
`_site/forth`, then runs every folder of `browsertest/tests` in a new tab of a
headless Brave (`BROWSERTEST_BROWSER` names another Chrome) through the
DevTools protocol. Brave draws WebGL on the GPU through ANGLE on EGL
(`--use-angle=gl-egl`). The page is served with the cross-origin isolation
headers. Results go to `browsertest/results/<time>/<test>/`, with
`summary.txt` for the run. `browsertest` is its own Go module, which pins
skycoin-cx-forth and the `microagents-cx.tools` module of
skycoin-cx-playground-android. That module's codingbench judges the coding
tasks, and its commit names the skycoin-cx-playground-android files whose
tapes the tests replay. `BROWSERTEST_FLAGS="-cx PATH"` names the native cx
that host steps run.

A test folder holds `steps.txt` and `expect.txt`, one step or check per line.
`$test`, `$results` and `$microagents` expand to the test folder, its results
folder and the skycoin-cx-playground-android files.

| Step | Does |
| --- | --- |
| `open PATH` | loads the page and waits until it is complete |
| `wait-text SELECTOR TEXT`, `wait-eval JS` | waits up to 60 s for the text in the element, or for the expression to be true |
| `click SELECTOR` | presses and releases the left mouse button at the centre of the element |
| `click-at SELECTOR X Y`, `drag SELECTOR X1 Y1 X2 Y2` | clicks at X, Y from the top left of the element, or presses at X1, Y1, moves to X2, Y2 in eight steps and releases there |
| `key NAME...` | Enter, Tab, Backspace, Delete, Escape, Home, End, PageUp, PageDown, the arrow keys or ctrl+a to ctrl+z, as key events |
| `type TEXT`, `type-file FILE` | one key event per character with the code of its key on a US keyboard, which a canvas program reads, ENTER for a newline |
| `files PATH FOLDER` | copies a host file or folder into bottle's filesystem |
| `files-flat PREFIX FOLDER` | copies the host files whose names start with PREFIX into FOLDER, the rest of each name its path with `+` for `/` |
| `spawn NAME CWD ARGV...` | runs a bottle process in a Worker, saves `NAME.stdout`, `NAME.stderr` and `NAME.exit` |
| `pull FOLDER NAME` | copies a folder of bottle's filesystem to `NAME/` in the results |
| `grid SELECTOR NAME` | saves the element's text as `NAME.grid.txt`, one line per row, and its size in character cells as `NAME.grid-size.txt` |
| `screenshot NAME` | saves the 1024x768 page as `NAME.png` |
| `host NAME CWD COMMAND` | runs a shell command on the host in a results folder, with `$CX`, `$CODINGBENCH`, `$BACKENDSTORE` and `$PAGE_ORIGIN` set |
| `shell NAME CWD COMMAND` | runs a command line in a shell of the workstation page (`desk.html`), saves `NAME.stdout`, `NAME.stderr` and `NAME.exit` |
| `eval JS`, `wait MS` | runs JavaScript in the page, or pauses |
| `eval-save NAME JS` | saves the value of the expression as `NAME.txt` |

| Check | Passes when |
| --- | --- |
| `exit NAME CODE` | the process or host command exited with CODE |
| `file-equals RESULT FILE` | the saved file equals the file |
| `contains RESULT TEXT`, `contains-file RESULT FILE` | the saved file contains the text, or the whole file |
| `lacks RESULT TEXT` | the saved file does not contain the text |
| `png NAME` | the screenshot is a 1024x768 PNG |
| `differs RESULT RESULT` | the two saved files differ |
| `same RESULT RESULT` | the two saved files are the same |

| Test | Checks |
| --- | --- |
| `cx-source-typed-run` | a program typed into the editor key by key runs, the output and editor grids and two screenshots |
| `ui-example-select-keyboard` | TAB and ARROWDOWN pick an example from the list, and it runs |
| `ui-examples-all` | every program of the example list prints what the native cx prints and exits 0 |
| `ui-stop-endless-loop` | the stop button ends a program that never ends with status 130 |
| `opengl-<example>` | each OpenGL example draws at least two colours on the canvas and exits 0 after stop, or fails with its known message |
| `games-<game>` | each game of the Games group loads, draws at least two colours and changes its picture when keys reach the canvas, or for a terminal game prints its result from typed input, and exits 0 |
| `opengl-input-events` | keys and a click on the canvas reach the GLFW key and mouse button callbacks with the GLFW codes and the cursor position |
| `cxos-boot` | DEEPLINE compiles in the page, shows its boot screen and reaches the desktop |
| `cxos-window` | a click on an icon opens a window, a drag of its title bar moves it, its close box closes it, and the APPS menu and escape open and close another from the keyboard |
| `cxos-window-two` | `new vault` in TERM opens a second VAULT window, which shows another folder and closes alone |
| `cxos-console` | commands typed into TERM run, and a file it writes is in bottle's filesystem |
| `cxos-term-cx` | `cx`, `cx check`, `cx build` and `cxcorefile` typed into TERM, and an endless loop that Ctrl+C stops |
| `cxos-files-kept` | a file written in TERM and a picture saved in Sketch are there after a reload |
| `cxos-skychat` | SKYCHAT makes a key, exchanges messages with the Go code of skywire through a local dmsg server, answers wrong and unknown keys in words, starts its program again when it ends, and has the same key after a reload. No frame takes a second |
| `cxos-replay` | DEEPLINE runs recorded events, also of windows that the agent moved, in a Worker without drawing, twice with the same state at the end, and a file that is no recording ends it with status 1. It needs no graphics card and runs in CI |
| `cxos-apps` | TRACE links through four relays, BevelDesk opens This Machine from its menu, Sketch paints with a drag, and PULSE shows the frame rate |
| `cxos-editor` | VAULT opens two files in two windows of EDITOR, keys and a click move the cursor, a long file scrolls, one file is saved, and the other is closed without a save and stays as it was |
| `cxos-agent-control` | the agent, with recorded steps, opens, moves, reads and closes TERM, writes a file and runs a program after a person allows it, and the key and messages of SKYCHAT stay out of its reach |
| `cxos-agent-window` | AGENT runs the example with no key and no backend, its buttons stop a program and open the setting |
| `agent-backend` | the setting refuses an address that is not on this computer, a failed request is sent again from the window, and the agent on both pages gets answers from a local `backendstore serve`, whose key no page has. The key and the model are not real |
| `workstation-agent-control` | the agent, with recorded steps, opens, moves, reads and closes a terminal, writes a file and runs a program after a person allows it, and paths out of the home folder are refused |
| `workstation-agent-window` | the agent window runs the example with no key and no backend, and Stop ends a program |
| `cx-stdin-typed-lines` | lines typed into the input box reach CX `read()` of a running program, in order |
| `cx-ir-build-and-run` | `cx build` in the browser and on the host, and `cxcorefile` runs both IR files in the browser |
| `cx-net-tcp-loopback`, `cx-net-udp-loopback` | the TCP and UDP tests of skycoin-cx run live on loopback and from their replay records |
| `cx-net-websocket-dmsg` | a CX dmsg client on the DEEPLINE page registers and exchanges Skychat messages with the Go code of skywire through the WebSocket of a local dmsg server |
| `cx-term-command-line` | the page runs the cx command lines of TERM: a program, one with three errors, a check, a build and its result, an endless loop that is stopped, refused flags and paths, and the fields of the answer to the agent. It needs no graphics card and runs in CI |
| `cx-skychat-service` | the chat program of SKYCHAT runs in a Worker and exchanges a message through a local dmsg server, with a small CX program in place of the window. It needs no graphics card and runs in CI |
| `forth-repl-typed-lines` | lines typed into the cx-forth REPL, ARROWUP history, and `CX-RUN fib` equal to the host cxforth |
| `microagent-<agent>-replay` | two replays of the femtoclaw, mimiclaw and zclaw CX ports print their expected output |
| `codingbench-<agent>-<task>` | the scripted-stub tape of each codingbench task replays with `++apply=1`, and `codingbench -mode judge` accepts the files |
| `workstation-desk` | the workstation runs cx from websh: several files and packages, a pipe, exit codes, file IO, an image, zip and unzip, and a CX HTTP server that a CX client, the page and the netscrape window reach over vnet |
| `workstation-editors` | two editor windows open at the same time each close when their own editor quits |
| `workstation-errors` | errors of the menu show in a box on the desktop, and a load names the files that were not loaded and loads the others |
| `workstation-native-compare` | programs of skycoin-cx tests/functional/ give the same output, errors and exit status in the workstation shell as the native cx |
| `workstation-project` | the menu entries download a folder as a zip file and load it back with a second file |
| `workstation-worker-interrupt-stdin` | cx runs in a Worker: an endless loop leaves the page working and Ctrl+C stops it with status 130, and lines typed in the terminal reach `read()` until Ctrl+D |

`browsertest/microagent-tests.sh` writes the micro agent folders from the
pinned skycoin-cx-playground-android commit, and `browsertest/opengl-tests.sh`
writes the OpenGL folders from `examples/opengl`, and `browsertest/games-tests.sh` writes the game folders from its list of games and their keys.

# Workstation

`desk.html` is a workstation in the same page set, the shape of
[shipyard](https://github.com/0magnet/shipyard): a [desk](https://github.com/0magnet/desk)
of windows with [websh](https://github.com/0magnet/websh) terminals, a file
manager, websh's editor and the [netscrape](https://github.com/0magnet/netscrape)
browser, all on bottle's jsfs. It is `web/cmd/cxdesk`, built into
`cxdesk.wasm`, with `cx-core.wasm` and `cx-core-image.wasm`, the cores of
skycoin-cx that run what `cx build` makes.

The code is in packages of the `web` module. A package imports only packages
with a lower number, and `web/cmd/cxdesk` holds the state, registers the apps
and starts them.

| Package | Holds |
| --- | --- |
| `n001_page` | every call to the JavaScript of the page, and `Failure`, the error of every operation, with `FailureShow`, which shows it on the desktop |
| `n002_filesystem` | the file functions, on afero |
| `n003_shell` | the shell and its commands, on websh |
| `n004_window` | the desk and its windows, on desk and winbox |
| `n005_terminal`, `n006_editor`, `n007_browser` | the windows of these names |
| `n008_project` | zip files, and folders to and from the computer of the person |
| `n009_control` | the typed commands of the agent and of the browser tests, which the page sends with `deskControl` |
| `n010_agent` | the window of the agent |

- `cx`, `cx-core`, `cx-core-image` and `cxcorefile` are programs in `/bin`,
  fetched the first time they run. `cx main.cx lib.cx`, `cx folder`, `cx
  build --target=image`, stdin, pipes and exit codes work as in a native
  shell, and each run is a new process.
- The home folder, `/home/user`, is kept in IndexedDB between visits. The
  first visit copies the examples and `web/seed` there.
  `project-save DIR` downloads a folder as a zip file and `project-load`
  brings a zip file, files or a folder back. `zip`, `unzip`, `download` and
  `upload` do it file by file.
- The `os` library of cx reads and writes jsfs. TCP on 127.0.0.1 is bottle's
  vnet, shared by every process in the tab, so a CX server started with `cx
  --enable=net http-server.cx &` is dialed by another CX process and opened
  by `browse 127.0.0.1:8080`. `netscrape.wasm` is fetched when a browser
  window first opens.
- `edit FILE` edits in the terminal, `open FILE` and a double click in the
  file manager open an editor window.

cx and its cores run in a Worker, so a program that never ends leaves the
page working and Ctrl+C stops it. Lines typed into the terminal and pipes
reach its stdin. A run with `--enable=net` runs on the page thread instead,
where vnet is, and a net program that never waits there holds the page.

# Agent

An agent can control both desktops, `desk.html` and `os.html`. In the
workstation it is the app `agent`, in DEEPLINE the window AGENT. Type a task, or
press Example, which needs no model and no key. The window shows each thing the
agent does and what came of it, and Stop ends the task. When a request to the
model fails, the window offers "Send the failed request again" (in DEEPLINE SEND
FAILED AGAIN), which continues the same task without a new message.

The agent can list, open, close, focus and move windows, read the text of a
window, list, read and write files in the home folder, and run a program. It
asks before it writes a file or runs a program, and shows the whole text or
command. "Allow all in this task" turns the questions off until the task ends.
Its file operations cannot leave the home folder. In DEEPLINE it cannot read the
messages or the key of SKYCHAT, and it runs only the commands of
[cx in TERM](#cx-in-term).

In DEEPLINE the answer to a program, in `answer.json` and in the talk of
`agentService.view()`, has fields for a score beside its text:

| Field | Holds |
| --- | --- |
| `output_exit_status_code` | the exit status, 1 for compile errors, 130 for a program that was stopped |
| `output_compile_error_count` | the errors of the compiler |
| `output_elapsed_milliseconds` | the time from the start of the Worker to the exit |
| `output_stop_reason` | `user`, `time-limit`, `output-limit`, or empty when the program ended by itself |

The agent is `cx-agent` of [skycoin-cx-agents](https://github.com/skycoin/skycoin-cx-agents),
a CX program. `make site` builds it into `cx-agent.wasm`, which runs in a
Worker. The desktops hold none of its code. The two sides pass each request and
its answer as files that are not kept, below `/tmp/cx-agent` and, for DEEPLINE,
`/home/cx/deepline/agent-link`.

| File in `dist/js` | Does |
| --- | --- |
| `agent-setting.js`, `agent-setting-form.js` | keep the address of the model backend, one for both desktops |
| `agent-service.js` | starts and stops the agent and keeps the talk |
| `agent-control.js` | checks each thing the agent asks for and does the file operations |
| `agent-permission.js` | asks the user |
| `agent-window.js`, `desk-agent.js` | the window and the commands of the workstation |
| `os-agent.js` | the window and the commands of DEEPLINE |
| `cx-command.js` | checks and runs a command line of `cx` for the agent and for TERM |

## A model

Without a setting a stand-in model answers. It runs in the page, asks no one
and only follows fixed steps. For a real model, build `backendstore` with `make
tools` in skycoin-cx-agents and start it on your computer:

    backendstore serve -memo=false -listen 127.0.0.1:18080 -allow-origin https://skycoin.github.io -upstream https://api.anthropic.com/v1/messages -api-key-file KEYFILE

Then press Model in the agent window and enter `http://127.0.0.1:18080`. The key
stays in KEYFILE on your computer. The page has no field for it and never gets
it, and it refuses an address that is not on the same computer. The browser may
ask whether the page may access apps on this device, which it must to reach the
backend. What the agent reads on the desktop goes to the model.

# Licence

The code of this repository is under the [BSD-1-Clause licence](LICENSE). The
hosted page also contains `cx-agent` of
[skycoin-cx-agents](https://github.com/skycoin/skycoin-cx-agents), which is
AGPL-3.0-only, so the site that `make site` builds is distributed
under the AGPL-3.0-only, except for the programs of the Games group, among them
chaosrack. They are separate works, and the notice does not cover them.

The agent is not in this repository. `make site`
fetches the commit named in the Makefile, puts its licence and notices in
`licences/` of the site, and writes the two commits that the site was built
from into `licence.html`, which every page links to.

# dmsg in the browser

A browser cannot open TCP connections, but dmsg servers also take a WebSocket.
`dist/js/dmsg-bridge.js` gives each public dmsg server a port on 127.0.0.1 of
vnet and pipes connections to its `wss` address. A CX program on `os.html`
reads `/home/cx/dmsg-servers.txt`, one line `PUBLIC-KEY PORT` per server, and
dials that port with `net.TCPDial`. `sys/net` reaches no other address on the
internet. The CX side of dmsg is in
[skywire-cx](https://github.com/skycoin/skywire-cx).

SKYCHAT uses this for the chat program in `examples/cxosskychatservice`, a cx
process of its own in a Worker. A dmsg handshake takes up to 3.5 seconds of
computation in CX, and on the page the picture would stop for that time. A Worker
has no loopback of its own, so `dist/js/vnet-link.js` joins it to the one of the
page. `dist/js/skychat-service.js` starts the program when the window first
connects to port 30070. The packages `dmsg`, `skychatdirect` and the ones they
import come from [skywire-cx](https://github.com/skycoin/skywire-cx) at the commit
`SKYWIRE_CX_COMMIT` in the Makefile.

# Server

The server is the root module. The pages are built from the `web` module. Both
pin the same skycoin-cx.

- Run `make run`. It builds the site and serves it with the API below:

```
Starting web service for CX playground on http://127.0.0.1:5336/
```

- In another terminal, run this as a hello world example:

```
curl -H "Content-Type: application/json" -X POST -d '{"code": "package main; import \"sys/string\"; func main() {string.PrintLine(\"Hello, world!\");}"}' http://localhost:5336/eval
```

- Get example file list
```
curl -H "Content-Type: application/json" -X GET http://localhost:5336/playground/examples
```

- Get example file content
```
curl -H "Content-Type: application/json" -X POST  -d '{"examplename": "example1.cx"}' http://localhost:5336/playground/examples/code
```

Each `/eval` and `/showast` request compiles and runs the program in a child
process, which is this binary started with `-cx-eval` or `-cx-ast`. The CX
compiler keeps process wide state, so reusing one process gave wrong results
from the second program on. A child that runs longer than 20 seconds is
killed and the reply ends with `Timed out.`

`make server-image` builds the site and then the docker image of
`docker/cx-playground-server.dockerfile`, which holds the server and the site. Run
it with:

```
docker run --rm -p 127.0.0.1:5336:5336 cx-playground-server
```

## Dependency graph

Made with [goda](https://github.com/loov/goda):

```
go run github.com/loov/goda@latest graph github.com/skycoin/skycoin-cx-playground/... | dot -Tsvg -o docs/skycoin-cx-playground-goda-graph.svg
```

![Dependency Graph](docs/skycoin-cx-playground-goda-graph.svg "github.com/skycoin/skycoin-cx-playground Dependency Graph")

## Lines of code

Made with [gocloc](https://github.com/hhatto/gocloc) (excludes `vendor/`, `node_modules/`, `.git/`):

```
gocloc --not-match-d='(vendor|node_modules|\.git)' .
```

```
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Go                              13            198            147           2367
Plain Text                      80             11              0           1056
JavaScript                       2             17             19            160
Markdown                         2             36              0            149
HTML                             2              0              0             53
Bourne Shell                     1              2             12             48
Makefile                         1              7              0             30
-------------------------------------------------------------------------------
TOTAL                          101            271            178           3863
-------------------------------------------------------------------------------
```
