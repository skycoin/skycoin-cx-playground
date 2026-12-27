// dmsgBridge lets a CX program on the page reach dmsg servers through
// sys/net. A browser cannot open TCP connections, but dmsg servers also take
// a WebSocket whose binary messages are the same bytes. Each server gets a
// port on 127.0.0.1 of bottle's vnet, and a connection to that port is piped
// to the WebSocket of the server. Nothing else on the internet is reachable.
(function () {
    "use strict";

    const portFirst = 30080;
    const listPath = "/home/cx/dmsg-servers.txt";

    // The public dmsg servers, from dmsg_servers in
    // deployment/services-config.json of skycoin/skywire.
    const serversPublic = [
        {publicKey: "0255117bf8d4687dacd5f7ac4c241f008060f1972911552a5b67b76f0e7922f5c7",
            url: "wss://ajkrc67y2ruh3lgv66weyja7acagb4mxfeivkks3m63w6dtzel24o.skywire.dev/dmsg"},
        {publicKey: "0281a102c82820e811368c8d028cf11b1a985043b726b1bcdb8fce89b27384b2cb",
            url: "wss://aka2cawifaqoqejwrsgqfdhrdmnjqucdw4tldpg3r7hitmttqszmw.skywire.dev/dmsg"},
        {publicKey: "02a2d4c346dabd165fd555dfdba4a7f4d18786fe7e055e562397cd5102bdd7f8dd",
            url: "wss://akrnjq2g3k6rmx6vkxp5xjfh6tiypbx6pycv4vrds7gvcav5274n2.skywire.dev/dmsg"},
        {publicKey: "02a49bc0aa1b5b78f638e9189be4ed095bac5d6839c828465a8350f80ac07629c0",
            url: "wss://aksjxqfkdnnxr5ry5emjxzhnbfn2yxlihhecqrs2qnipqcwaoyu4a.skywire.dev/dmsg"},
        {publicKey: "02c483938539bd7820f72e48ed6056bab68e221e1108d23965a2903221495e4af7",
            url: "wss://alcihe4fhg6xqihxfzeo2ycwxk3i4iq6ceeneolfukideikjlzfpo.skywire.dev/dmsg"},
        {publicKey: "0326978f5a53aff537dbb47fed58b1f123af3b00132d365f1309a14db4168dcff7",
            url: "wss://amtjpd22kox7kn63wr762wfr6er26oyacmwtmxytbgqu3nawrxh7o.skywire.dev/dmsg"},
        {publicKey: "03717576ada5b1744e395c66c2bb11cea73b0e23d0dcd54422139b1a7f12e962c4",
            url: "wss://anyxk5vnuwyxitrzlrtmfoyrz2ttwdrd2donkrbcconru7ys5frmi.skywire.dev/dmsg"},
        {publicKey: "0371ab4bcff7b121f4b91f6856d6740c6f9dc1fe716977850aeb5d84378b300a13",
            url: "wss://any2ws6p66ysd5fzd5ufnvtubrxz3qp6ofuxpbik5noyin4lgafbg.skywire.dev/dmsg"},
        {publicKey: "03f57e7cf26c0764c5ab659a606add056ddf8bfad4f5bc7e8613cad05e5f228adf",
            url: "wss://ap2x47hsnqdwjrnlmwnga2w5avw57c722t23y7ugcpfnaxs7ekfn6.skywire.dev/dmsg"},
    ];

    let portNext = portFirst;

    // urlAllowed takes wss addresses, and ws on this machine for the tests.
    function urlAllowed(text) {
        const url = new URL(text);
        return url.protocol === "wss:" || (url.protocol === "ws:" && url.hostname === "127.0.0.1");
    }

    // connectionPipe moves bytes between side b of a vnet connection and a new
    // WebSocket until one of them closes.
    function connectionPipe(connection, url) {
        const socket = new WebSocket(url);
        socket.binaryType = "arraybuffer";
        const pump = () => {
            if (socket.readyState !== WebSocket.OPEN) {
                return;
            }
            for (let bytes = vnet.recv(connection, "b"); bytes; bytes = vnet.recv(connection, "b")) {
                socket.send(bytes);
            }
            if (vnet.eof(connection, "b")) {
                socket.close();
                return;
            }
            vnet.onReadable(connection, "b", pump);
        };
        socket.onopen = pump;
        socket.onmessage = (event) => vnet.send(connection, "b", new Uint8Array(event.data));
        // An error is always followed by close.
        socket.onclose = () => vnet.close(connection, "b");
    }

    // serversServe opens a port for each server and writes the list a CX
    // program reads, one line "PUBLIC-KEY PORT" per server.
    function serversServe(servers) {
        let list = "";
        for (const server of servers) {
            if (!urlAllowed(server.url)) {
                throw new Error("not a wss address: " + server.url);
            }
            const port = portNext++;
            if (!vnet.listen(port, (connection) => connectionPipe(connection, server.url))) {
                throw new Error("port " + port + " is in use");
            }
            list += server.publicKey + " " + port + "\n";
        }
        jsfs.mkdirp("/home/cx");
        jsfs.writeFile(listPath, list);
    }

    globalThis.dmsgBridge = {listPath, serversPublic, serversServe};
})();
