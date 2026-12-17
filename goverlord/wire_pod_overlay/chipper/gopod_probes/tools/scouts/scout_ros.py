"""Minimal ROS1 (TCPROS) client for the Moorebot Scouts - no ROS install needed.
roller_eye/frame (Scout-open-source/roller_eye/msg/frame.msg): audio/video frames."""
import hashlib, re, socket, struct, threading, time, xmlrpc.client
from xmlrpc.server import SimpleXMLRPCServer

FRAME_TYPE = "roller_eye/frame"
FRAME_TEXT = "\n".join([
    "int8 VIDEO_STREAM_H264=0", "int8 VIDEO_STREAM_JPG=1", "int8 AUDIO_STREAM_AAC=2",
    "uint32 seq", "uint64 stamp", "uint32 session", "int8 type", "uint32 oseq",
    "int32 par1", "int32 par2", "int32 par3", "int32 par4", "uint8[] data"])
FRAME_MD5 = hashlib.md5(FRAME_TEXT.encode()).hexdigest()
FRAME_DEF = FRAME_TEXT + "\n"


def my_ip(host):
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.connect((host, 11311))
    ip = s.getsockname()[0]
    s.close()
    return ip


def header(fields):
    out = b""
    for k, v in fields.items():
        kv = ("%s=%s" % (k, v)).encode()
        out += struct.pack("<I", len(kv)) + kv
    return struct.pack("<I", len(out)) + out


def read_header(sock):
    n = struct.unpack("<I", recv_n(sock, 4))[0]
    raw = recv_n(sock, n)
    out, i = {}, 0
    while i < len(raw):
        ln = struct.unpack("<I", raw[i:i + 4])[0]
        k, _, v = raw[i + 4:i + 4 + ln].decode(errors="replace").partition("=")
        out[k] = v
        i += 4 + ln
    return out


def recv_n(sock, n):
    b = b""
    while len(b) < n:
        c = sock.recv(n - len(b))
        if not c:
            raise ConnectionError("closed")
        b += c
    return b


def pack_frame(seq, ftype, par1, par2, par3, data, par4=0, session=2000, oseq=0, stamp=None):
    if stamp is None:
        stamp = int(time.monotonic() * 1000)  # milliseconds, like the Scout's own frames
    body = struct.pack("<IQIbIiiii", seq, stamp, session, ftype, oseq, par1, par2, par3, par4)
    body += struct.pack("<I", len(data)) + data
    return struct.pack("<I", len(body)) + body


def unpack_frame(body):
    seq, stamp, session, ftype, oseq, p1, p2, p3, p4 = struct.unpack("<IQIbIiiii", body[:37])
    n = struct.unpack("<I", body[37:41])[0]
    return dict(seq=seq, type=ftype, par1=p1, par2=p2, par3=p3, par4=p4, data=body[41:41 + n])


class Node:
    """One node on a Scout's ROS master: a slave API so the master and subscribers can reach us."""

    def __init__(self, host, name="/gopod"):
        self.host, self.name = host, name
        self.me = my_ip(host)
        self.master = xmlrpc.client.ServerProxy("http://%s:11311" % host)
        self.pubs = {}  # topic -> listening socket port
        self.rpc = SimpleXMLRPCServer((self.me, 0), logRequests=False, allow_none=True)
        self.uri = "http://%s:%d/" % (self.me, self.rpc.server_address[1])
        self.rpc.register_function(self._request_topic, "requestTopic")
        self.rpc.register_function(lambda *a: [1, "", 0], "getPid")
        self.rpc.register_function(lambda *a: [1, "", 0], "publisherUpdate")
        self.rpc.register_function(lambda *a: [1, "", 0], "paramUpdate")
        self.rpc.register_function(lambda *a: [1, "", 0], "shutdown")
        threading.Thread(target=self.rpc.serve_forever, daemon=True).start()

    def _request_topic(self, caller, topic, protocols):
        if topic not in self.pubs:
            return [0, "not published", []]
        return [1, "", ["TCPROS", self.me, self.pubs[topic]["port"]]]

    # --- subscribe: read frames from a topic the Scout publishes
    def subscribe_one(self, topic, timeout=10):
        code, msg, uris = self.master.registerSubscriber(self.name, topic, FRAME_TYPE, self.uri)
        try:
            for uri in uris:
                uri = re.sub(r"//[^:/]+:", "//%s:" % self.host, uri)  # the Scout names itself by hostname
                code, msg, proto = xmlrpc.client.ServerProxy(uri).requestTopic(self.name, topic, [["TCPROS"]])
                s = socket.create_connection((self.host, proto[2]), timeout=timeout)
                s.sendall(header({"callerid": self.name, "topic": topic, "md5sum": FRAME_MD5, "type": FRAME_TYPE}))
                h = read_header(s)
                if "error" in h:
                    raise RuntimeError(h["error"])
                n = struct.unpack("<I", recv_n(s, 4))[0]
                f = unpack_frame(recv_n(s, n))
                s.close()
                return f
        finally:
            self.master.unregisterSubscriber(self.name, topic, self.uri)

    # --- publish: frames the Scout subscribes to (its speaker: /net_audio_frame)
    def advertise(self, topic, mtype=FRAME_TYPE, md5=FRAME_MD5, mdef=FRAME_DEF):
        ls = socket.socket()
        ls.bind((self.me, 0))
        ls.listen(5)
        state = {"port": ls.getsockname()[1], "conns": [], "ready": threading.Event()}
        self.pubs[topic] = state

        def accept():
            while True:
                c, _ = ls.accept()
                try:
                    read_header(c)
                    c.sendall(header({"callerid": self.name, "topic": topic, "md5sum": md5,
                                      "type": mtype, "message_definition": mdef, "latching": "0"}))
                    state["conns"].append(c)
                    state["ready"].set()
                except Exception:
                    c.close()
        threading.Thread(target=accept, daemon=True).start()
        self.master.registerPublisher(self.name, topic, mtype, self.uri)
        return state

    def publish(self, topic, raw):
        for c in list(self.pubs[topic]["conns"]):
            try:
                c.sendall(raw)
            except Exception:
                self.pubs[topic]["conns"].remove(c)

    def unadvertise(self, topic):
        self.master.unregisterPublisher(self.name, topic, self.uri)
