"""Play a wav on a Moorebot Scout's speaker: AAC/ADTS 16000 Hz mono (the speaker's own rate -
any other rate gets resampled packet by packet on the Scout and clicks), one frame per
/net_audio_frame message, sent at real-time pace. The speaker holds only 5 packets and
sleeps 1 s when it wakes, so the sound starts after a lead-in of silence and stays 2 packets ahead.
Usage: scout_play.py <host> <file.wav> [volume] [lead-in seconds] - volume left out: scouts.volume
in the settings (10_robots.json)."""
import json, os, subprocess, sys, time
import scout_ros as r

RATE, FRAME_SAMPLES = 16000, 1024
AHEAD_FRAMES = 2
LEAD_IN_MS = 1500


def adts_frames(wav, volume=1.0, lead_in_ms=LEAD_IN_MS):
    aac = subprocess.run(["ffmpeg", "-v", "error", "-i", wav, "-ac", "1", "-ar", str(RATE),
                          "-af", "adelay=%d,volume=%s,alimiter=limit=0.97" % (lead_in_ms, volume), "-c:a", "aac", "-b:a", "48k", "-f", "adts", "-"],
                         capture_output=True, check=True).stdout
    i, out = 0, []
    while i + 7 <= len(aac):
        if aac[i] != 0xFF or (aac[i + 1] & 0xF0) != 0xF0:
            i += 1
            continue
        n = ((aac[i + 3] & 0x03) << 11) | (aac[i + 4] << 3) | (aac[i + 5] >> 5)
        out.append(aac[i:i + n])
        i += n
    return out


def play(host, wav, volume=1.0, lead_in_ms=LEAD_IN_MS):
    frames = adts_frames(wav, volume, lead_in_ms)
    node = r.Node(host)
    topic = "/net_audio_frame"
    pub = node.advertise(topic)
    if not pub["ready"].wait(10):
        node.unadvertise(topic)
        raise RuntimeError("the Scout's speaker didn't connect")
    time.sleep(0.3)
    step = FRAME_SAMPLES / RATE
    ahead = AHEAD_FRAMES
    t0 = time.time()
    base = int(time.monotonic() * 1000)
    for i, f in enumerate(frames):
        stamp = base + round(i * FRAME_SAMPLES * 1000 / RATE)  # milliseconds, one frame every 64 ms
        node.publish(topic, r.pack_frame(i, 2, RATE, 16, 1, f, stamp=stamp))
        wait = t0 + (i + 1 - ahead) * step - time.time()
        if wait > 0:
            time.sleep(wait)
    time.sleep(0.5)
    node.unadvertise(topic)
    return len(frames), len(frames) * step


def settings_volume():
    """scouts.volume in the settings, beside this tool in the repo; 1.0 when it isn't there."""
    here = os.path.dirname(os.path.abspath(__file__))
    try:
        with open(os.path.join(here, "..", "..", "..", "webroot", "gopod_settings", "10_robots.json")) as f:
            return float(json.load(f)["scouts"]["volume"])
    except (OSError, ValueError, KeyError):
        return 1.0


if __name__ == "__main__":
    lead = round(float(sys.argv[4]) * 1000) if len(sys.argv) > 4 else LEAD_IN_MS
    n, secs = play(sys.argv[1], sys.argv[2], float(sys.argv[3]) if len(sys.argv) > 3 else settings_volume(), lead)
    print("sent %d frames (%.1f s) to %s" % (n, secs, sys.argv[1]))
