#!/usr/bin/env python3
"""What a Scout senses now, read-only: the distance clear ahead (its distance sensor) and what its
own AI sees (person, cat, dog...), if its detection is on. Prints one JSON line:
{"cm": 34, "sees": "person"} - cm null with no good reading, sees "" with nothing seen.

usage: scout_sense.py <scout address> [seconds to watch for a sighting, default 2]

A song's wait (prints SCOUT_SENSE_OK either way - the song goes on when it's met or the time is up):
  scout_sense.py <scout address> distance <cm> <seconds>   until something is that close ahead
  scout_sense.py <scout address> sees <what> <seconds>     until its AI sees it (person, cat, dog, anything)
"""
import json
import math
import re
import socket
import struct
import sys
import time
import xmlrpc.client

import scout_ros as r


def read_one(node, topic, timeout):
    """One raw message off a Scout topic (any type), or None in timeout seconds."""
    code, msg, uris = node.master.registerSubscriber(node.name, topic, "*", node.uri)
    try:
        for uri in uris:
            uri = re.sub(r"//[^:/]+:", "//%s:" % node.host, uri)
            code, msg, proto = xmlrpc.client.ServerProxy(uri).requestTopic(node.name, topic, [["TCPROS"]])
            s = socket.create_connection((node.host, proto[2]), timeout=timeout)
            try:
                s.sendall(r.header({"callerid": node.name, "topic": topic, "md5sum": "*", "type": "*"}))
                r.read_header(s)
                n = struct.unpack("<I", r.recv_n(s, 4))[0]
                return r.recv_n(s, n)
            except (socket.timeout, OSError):
                return None
            finally:
                s.close()
    finally:
        node.master.unregisterSubscriber(node.name, topic, node.uri)
    return None


def skip_header(b):
    """sensor header: seq, stamp (2), frame_id string - its length."""
    n = struct.unpack("<I", b[12:16])[0]
    return 16 + n


def distance_cm(b):
    """sensor_msgs/Range: radiation type, field of view, min, max, range (metres)."""
    if not b:
        return None
    o = skip_header(b)
    lo, hi, rng = struct.unpack("<fff", b[o + 5:o + 17])
    if math.isnan(rng) or math.isinf(rng) or rng < lo or rng > hi:
        return None
    return round(rng * 100)


def sighting(b):
    """roller_eye/detect: seq, score, index, name."""
    if not b:
        return ""
    n = struct.unpack("<I", b[12:16])[0]
    return b[16:16 + n].decode("utf-8", "replace").strip()


def wait(node, kind, want, seconds):
    """read until it's met or the time is up; the last reading either way."""
    end = time.monotonic() + seconds
    while True:
        left = max(0.5, end - time.monotonic())
        if kind == "distance":
            cm = distance_cm(read_one(node, "/SensorNode/tof", min(2, left)))
            if cm is not None and cm <= float(want):
                return True, f"something {cm} cm ahead"
            seen = f"clear ahead ({cm} cm)" if cm is not None else "no distance reading"
        else:
            sees = sighting(read_one(node, "/CoreNode/obj", min(2, left)))
            if sees and (want == "anything" or sees.lower() == want.lower()):
                return True, f"sees {sees}"
            seen = f"saw {sees}" if sees else "saw nothing"
        if time.monotonic() >= end:
            return False, seen
        time.sleep(0.2)


def main():
    host = sys.argv[1]
    if len(sys.argv) > 2 and sys.argv[2] in ("distance", "sees"):
        kind, want, seconds = sys.argv[2], sys.argv[3], float(sys.argv[4])
        met, seen = wait(r.Node(host, name="/gopod_sense"), kind, want, seconds)
        print(f"SCOUT_SENSE_OK {kind} {'met' if met else 'time up'}: {seen}")
        return
    watch = float(sys.argv[2]) if len(sys.argv) > 2 else 2.0
    node = r.Node(host, name="/gopod_sense")
    out = {"cm": distance_cm(read_one(node, "/SensorNode/tof", 5)),
           "sees": sighting(read_one(node, "/CoreNode/obj", watch))}
    print(json.dumps(out))


if __name__ == "__main__":
    main()
