#!/usr/bin/env python3
"""A Scout's camera, live: its pictures (/CoreNode/jpg), one after another, out as a motion-JPEG
stream on stdout - for a player to show (scout1-cam / scout2-cam: ffplay). Read-only: nothing on
the Scout moves or changes. It ends when the player closes, or the Scout stops sending.

usage: scout_view.py <scout address> | ffplay -f mjpeg -
"""
import re
import socket
import struct
import sys
import xmlrpc.client

import scout_ros as r

TOPIC = "/CoreNode/jpg"


def main():
    node = r.Node(sys.argv[1], name="/gopod_view")
    code, msg, uris = node.master.registerSubscriber(node.name, TOPIC, "*", node.uri)
    try:
        for uri in uris:
            uri = re.sub(r"//[^:/]+:", "//%s:" % node.host, uri)
            code, msg, proto = xmlrpc.client.ServerProxy(uri).requestTopic(node.name, TOPIC, [["TCPROS"]])
            s = socket.create_connection((node.host, proto[2]), timeout=10)
            try:
                s.sendall(r.header({"callerid": node.name, "topic": TOPIC, "md5sum": "*", "type": "*"}))
                r.read_header(s)
                out = sys.stdout.buffer
                while True:
                    b = r.recv_n(s, struct.unpack("<I", r.recv_n(s, 4))[0])
                    i, j = b.find(b"\xff\xd8"), b.rfind(b"\xff\xd9")
                    if i >= 0 and j > i:
                        out.write(b[i:j + 2])
                        out.flush()
            except (socket.timeout, OSError, BrokenPipeError):
                pass
            finally:
                s.close()
    finally:
        node.master.unregisterSubscriber(node.name, TOPIC, node.uri)


if __name__ == "__main__":
    try:
        main()
    except (KeyboardInterrupt, BrokenPipeError):
        pass
