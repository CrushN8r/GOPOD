#!/usr/bin/env python3
"""A Scout's camera, live: its pictures one after another, out as a motion-JPEG stream on stdout -
for a player to show (scout1-cam / scout2-cam: ffplay) or Wire-Pod's scout-cams page. Read-only:
nothing on the Scout moves or changes. It ends when the player closes, or the Scout stops sending.

usage: scout_view.py <scout address> | ffplay -f mjpeg -
       scout_view.py <scout address> sized             each picture after its length (4 bytes,
                                                       little-endian), for Wire-Pod's scout-cams page
       scout_view.py <scout address> [sized] h264 WxH  from the Scout's video (/CoreNode/h264, about
                                                       30 a second) instead of its pictures
                                                       (/CoreNode/jpg, about 6): ffmpeg here turns it
                                                       into pictures WxH (1280x720)
"""
import re
import socket
import struct
import subprocess
import sys
import threading
import xmlrpc.client

import scout_ros as r


def frames(node, topic):
    """The topic's frames' data, one after another."""
    code, msg, uris = node.master.registerSubscriber(node.name, topic, "*", node.uri)
    try:
        for uri in uris:
            uri = re.sub(r"//[^:/]+:", "//%s:" % node.host, uri)
            code, msg, proto = xmlrpc.client.ServerProxy(uri).requestTopic(node.name, topic, [["TCPROS"]])
            s = socket.create_connection((node.host, proto[2]), timeout=10)
            try:
                s.sendall(r.header({"callerid": node.name, "topic": topic, "md5sum": "*", "type": "*"}))
                r.read_header(s)
                while True:
                    yield r.unpack_frame(r.recv_n(s, struct.unpack("<I", r.recv_n(s, 4))[0]))["data"]
            except (socket.timeout, OSError, ConnectionError):
                pass
            finally:
                s.close()
    finally:
        node.master.unregisterSubscriber(node.name, topic, node.uri)


def pictures_from_video(node, size):
    """The Scout's video through ffmpeg: whole JPEG pictures, one after another."""
    w, _, h = size.partition("x")
    ff = subprocess.Popen(["ffmpeg", "-hide_banner", "-loglevel", "error", "-fflags", "nobuffer", "-probesize", "32768", "-analyzeduration", "0",
                           "-flags", "low_delay", "-f", "h264", "-i", "pipe:0", "-vf", "scale=%s:%s" % (w, h),
                           "-q:v", "5", "-f", "image2pipe", "-c:v", "mjpeg", "pipe:1"],
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE)

    def feed():
        try:
            for data in frames(node, "/CoreNode/h264"):
                ff.stdin.write(data)
                ff.stdin.flush()
        except (OSError, ValueError):
            pass
        finally:
            try:
                ff.stdin.close()
            except OSError:
                pass

    threading.Thread(target=feed, daemon=True).start()
    buf = b""
    try:
        while True:
            chunk = ff.stdout.read1(1 << 16)
            if not chunk:
                return
            buf += chunk
            while True:  # ffmpeg's own pictures: no thumbnails inside, so the first end mark ends one
                i = buf.find(b"\xff\xd8")
                j = buf.find(b"\xff\xd9", i + 2) if i >= 0 else -1
                if j < 0:
                    break
                yield buf[i:j + 2]
                buf = buf[j + 2:]
    finally:
        ff.kill()


def main():
    args = sys.argv[2:]
    sized = "sized" in args
    node = r.Node(sys.argv[1], name="/gopod_view")
    if "h264" in args:
        at = args.index("h264")
        pictures = pictures_from_video(node, args[at + 1] if at + 1 < len(args) else "1280x720")
    else:
        pictures = (b[b.find(b"\xff\xd8"):b.rfind(b"\xff\xd9") + 2] for b in frames(node, "/CoreNode/jpg")
                    if 0 <= b.find(b"\xff\xd8") < b.rfind(b"\xff\xd9"))
    out = sys.stdout.buffer
    for pic in pictures:
        if sized:
            out.write(struct.pack("<I", len(pic)))
        out.write(pic)
        out.flush()


if __name__ == "__main__":
    try:
        main()
    except (KeyboardInterrupt, BrokenPipeError):
        pass
