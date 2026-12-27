// vnetLink joins the loopback networks of the page and of one Worker, as
// bottle's vnet lives in one of them only. A program in the Worker reaches the
// ports of the page, and the page the ports that the Worker listens on. The two
// ends talk over a BroadcastChannel with a name that only they know.
// onListen(port) runs before the page listens on a port for the Worker.
globalThis.vnetLink = function (channelName, side, onListen) {
    "use strict";

    const channel = new BroadcastChannel(channelName);
    const pipes = new Map(); // link number -> {connection, end}
    const portsForwarded = new Set();
    const listen = vnet.listen.bind(vnet);
    const dial = vnet.dial.bind(vnet);
    const unlisten = vnet.unlisten.bind(vnet);
    let linkNext = 1;

    function pipeStart(link, connection, end) {
        pipes.set(link, {connection, end});
        const pump = () => {
            for (let bytes = vnet.recv(connection, end); bytes; bytes = vnet.recv(connection, end)) {
                channel.postMessage({link, bytes});
            }
            if (vnet.eof(connection, end)) {
                if (pipes.delete(link)) {
                    channel.postMessage({link, closed: true});
                }
                vnet.close(connection, end);
                return;
            }
            vnet.onReadable(connection, end, pump);
        };
        pump();
    }

    // connectionForward carries a connection, whose accepter this side is, to a
    // port of the other side.
    function connectionForward(connection, port) {
        const link = side + linkNext++;
        channel.postMessage({link, dial: port});
        pipeStart(link, connection, "b");
    }

    channel.onmessage = ({data}) => {
        if (data.listen !== undefined) {
            if (onListen) {
                onListen(data.listen);
            }
            if (listen(data.listen, (connection) => connectionForward(connection, data.listen))) {
                portsForwarded.add(data.listen);
            }
            return;
        }
        if (data.unlisten !== undefined) {
            if (portsForwarded.delete(data.unlisten)) {
                unlisten(data.unlisten);
            }
            return;
        }
        if (data.dial !== undefined) {
            const connection = dial(data.dial);
            if (connection < 0) {
                channel.postMessage({link: data.link, closed: true});
            } else {
                pipeStart(data.link, connection, "a");
            }
            return;
        }
        const pipe = pipes.get(data.link);
        if (!pipe) {
            return;
        }
        if (data.closed) {
            pipes.delete(data.link);
            vnet.close(pipe.connection, pipe.end);
        } else {
            vnet.send(pipe.connection, pipe.end, data.bytes);
        }
    };

    // The programs of the Worker call vnet as they do on the page.
    if (side === "worker") {
        vnet.listen = (port, onconn, owner) => {
            const listening = listen(port, onconn, owner);
            if (listening) {
                channel.postMessage({listen: port});
            }
            return listening;
        };
        vnet.unlisten = (port) => {
            unlisten(port);
            channel.postMessage({unlisten: port});
        };
        // A port of the page that nothing listens on closes the connection at
        // once, as the answer comes after dial returned.
        vnet.dial = (port, owner) => {
            if (vnet.listening(port)) {
                return dial(port, owner);
            }
            const portLocal = "forward " + linkNext;
            listen(portLocal, (connection) => connectionForward(connection, port));
            const connection = dial(portLocal, owner);
            unlisten(portLocal);
            return connection;
        };
    }

    // close ends every connection between the two sides.
    function close() {
        for (const port of portsForwarded) {
            unlisten(port);
        }
        portsForwarded.clear();
        for (const {connection, end} of pipes.values()) {
            vnet.close(connection, end);
        }
        pipes.clear();
        channel.close();
    }

    return {connectionForward, close};
};
