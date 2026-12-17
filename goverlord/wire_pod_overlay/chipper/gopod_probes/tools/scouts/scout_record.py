"""Record a Moorebot Scout's microphone (/CoreNode/aac, AAC/ADTS 22050 Hz mono) to a wav.
Usage: scout_record.py <seconds> <host>=<name> [<host>=<name> ...] - all record at the same time."""
import os, re, socket, struct, subprocess, sys, threading, time, xmlrpc.client
import scout_ros as r

TOPIC = "/CoreNode/aac"
OUT_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), "recordings")


def record(host, name, seconds, stamp, results):
    node = r.Node(host)
    try:
        code, msg, uris = node.master.registerSubscriber(node.name, TOPIC, r.FRAME_TYPE, node.uri)
        uri = re.sub(r"//[^:/]+:", "//%s:" % host, uris[0])  # the Scout names itself by hostname
        code, msg, proto = xmlrpc.client.ServerProxy(uri).requestTopic(node.name, TOPIC, [["TCPROS"]])
        s = socket.create_connection((host, proto[2]), timeout=10)
        s.sendall(r.header({"callerid": node.name, "topic": TOPIC, "md5sum": r.FRAME_MD5, "type": r.FRAME_TYPE}))
        r.read_header(s)
        aac, frames, end = bytearray(), 0, time.time() + seconds
        while time.time() < end:
            n = struct.unpack("<I", r.recv_n(s, 4))[0]
            body = r.recv_n(s, n)
            aac += body[41:]  # 37 header bytes + 4-byte data length, then one ADTS frame
            frames += 1
        s.close()
    finally:
        try:
            node.master.unregisterSubscriber(node.name, TOPIC, node.uri)
        except Exception:
            pass
    os.makedirs(OUT_DIR, exist_ok=True)
    wav = os.path.join(OUT_DIR, "%s_%s.wav" % (name, stamp))
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-f", "aac", "-i", "-", wav], input=bytes(aac), check=True)
    level = subprocess.run(["ffmpeg", "-i", wav, "-af", "volumedetect", "-f", "null", "-"],
                           capture_output=True, text=True).stderr
    peak = re.search(r"max_volume: (\S+ dB)", level)
    results.append("%s (%s): %d frames, loudest %s -> %s" % (name, host, frames, peak.group(1) if peak else "?", wav))


if __name__ == "__main__":
    seconds = float(sys.argv[1])
    stamp = time.strftime("%Y%m%d_%H%M%S")
    results, threads = [], []
    for arg in sys.argv[2:]:
        host, name = arg.split("=", 1)
        t = threading.Thread(target=record, args=(host, name, seconds, stamp, results))
        t.start()
        threads.append(t)
    for t in threads:
        t.join()
    print("\n".join(results))
