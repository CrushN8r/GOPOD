"""A Cozmo app clip's own sounds, made into one sound file next to the clip: each of the clip's sound
cues (its sound events) at its time, one of the event's takes picked at random, mixed together.
The Cozmo's helper plays it with the clip, mixed in with any sound it is playing.

    cozmo_clip_sound.py <clip file> <clip name>     e.g. anim_petdetection_01 anim_petdetection_dog_02

Its pieces are the Cozmo app's own, kept on this machine (cozmos.anims, cozmos.app_sound), never in the
repo: the app's sound pack (AudioAssets.zip), a Wwise decoder (vgmstream-cli) and pycozmo to read the
clip (cozmos.app_sound_python). The sound file is at the Cozmo's own rate (cozmos.sound_rate), mono 16-bit."""
import json
import os
import random
import struct
import subprocess
import sys
import wave
import xml.etree.ElementTree as ET
import zipfile

HERE = os.path.dirname(os.path.abspath(__file__))
SETTINGS = os.path.join(HERE, "..", "..", "..", "webroot", "gopod_settings", "10_robots.json")


def settings():
    return json.load(open(SETTINGS))["cozmos"]


RATE = settings()["sound_rate"]


def cues(path, clip):
    """the clip's sound cues: (ms, event ids, volume)."""
    from pycozmo import anim_encoder
    found = next(c for c in anim_encoder.AnimClips.from_fb_file(path).clips if c.name == clip)
    return [(k.trigger_time_ms, list(k.audio_event_ids), k.volume)
            for k in found.keyframes if type(k).__name__ == "AnimRobotAudio"]


def banks(pack):
    """every sound-bank object, by id: (type, its bytes)."""
    objs = {}
    for name in [n for n in pack.namelist() if n.endswith(".bnk")]:
        b, i = pack.read(name), 0
        while i + 8 <= len(b):
            tag, n = b[i:i + 4], struct.unpack("<I", b[i + 4:i + 8])[0]
            if tag == b"HIRC":
                d, j = b[i + 8:i + 8 + n], 4
                for _ in range(struct.unpack("<I", d[:4])[0]):
                    t, size, oid = d[j], struct.unpack("<I", d[j + 1:j + 5])[0], struct.unpack("<I", d[j + 5:j + 9])[0]
                    objs[oid] = (t, d[j + 9:j + 5 + size])
                    j += 5 + size
            i += 8 + n
    return objs


def takes(objs, event):
    """the sound files an event can play: its play actions' targets, and what sits under them."""
    sounds = {o: struct.unpack("<I", p[5:9])[0] for o, (t, p) in objs.items() if t == 2}

    def under(target, depth=0):
        if target in sounds:
            return {sounds[target]}
        if depth > 4:
            return set()
        tb, out = struct.pack("<I", target), set()
        for o, (t, p) in objs.items():
            if t in (2, 5, 6, 7) and o != target and tb in p[:80]:  # its parent's id sits early in its node
                out |= under(o, depth + 1)
        return out
    if event not in objs:
        return set()
    p = objs[event][1]
    out = set()
    for k in range(struct.unpack("<I", p[:4])[0]):
        t, a = objs.get(struct.unpack("<I", p[4 + 4 * k:8 + 4 * k])[0], (0, b""))
        if t == 3 and struct.unpack("<H", a[:2])[0] >> 8 == 4:  # a play action
            out |= under(struct.unpack("<I", a[2:6])[0])
    return out


def decoded(pack, cache, wem, tool):
    """a sound file from the pack as samples at RATE."""
    import numpy as np
    out = os.path.join(cache, "%d.wav" % wem)
    if not os.path.exists(out):
        name = next(n for n in pack.namelist() if os.path.basename(n) == "%d.wem" % wem)
        src = os.path.join(cache, "%d.wem" % wem)
        open(src, "wb").write(pack.read(name))
        raw = out + ".raw.wav"
        subprocess.run([tool, "-o", raw, src], check=True, capture_output=True)
        subprocess.run(["sox", raw, "-r", str(RATE), "-c", "1", "-b", "16", out], check=True, capture_output=True)
        os.remove(raw)
        os.remove(src)
    with wave.open(out) as w:
        return np.frombuffer(w.readframes(w.getnframes()), dtype="<i2").astype(np.float32)


def main(name, clip):
    import numpy as np
    cz = settings()
    anims, app = os.path.expanduser(cz["anims"]), os.path.expanduser(cz["app_sound"])
    pack = zipfile.ZipFile(os.path.join(app, "AudioAssets.zip"))
    info = ET.fromstring(pack.read("SoundbanksInfo.xml"))
    names = {f.get("Id"): f.findtext("ShortName") or "" for f in info.iter("File")}
    events = {e.get("Id"): e.get("Name") for e in info.iter("Event")}
    cache = os.path.join(app, "cache")
    os.makedirs(cache, exist_ok=True)
    objs, parts = banks(pack), []
    flat = lambda s: s.lower().replace("_", "").replace(".wav", "")
    for ms, ids, volume in cues(os.path.join(anims, name + ".bin"), clip):
        for event in ids:
            key = flat(events.get(str(event), "").replace("Play__", "", 1))
            found = sorted(takes(objs, event))
            fits = [w for w in found if key and key in flat(names.get(str(w), ""))] or found
            if fits:
                parts.append((ms, decoded(pack, cache, random.choice(fits), os.path.join(app, "vgmstream-cli")) * volume))
    if not parts:
        print("COZMO_CLIP_SOUND none %s - the clip has no sounds" % clip)
        return 1
    length = max(round(ms * RATE / 1000) + len(s) for ms, s in parts)
    mix = np.zeros(length, dtype=np.float32)
    for ms, s in parts:
        at = round(ms * RATE / 1000)
        mix[at:at + len(s)] += s
    peak = float(np.abs(mix).max())
    if peak > 0.9 * 32767:  # sounds on top of each other: the whole mix down, no clipping
        mix *= 0.9 * 32767 / peak
    out = os.path.join(anims, clip + ".wav")
    with wave.open(out, "w") as w:
        w.setnchannels(1)
        w.setsampwidth(2)
        w.setframerate(RATE)
        w.writeframes(np.clip(mix, -32768, 32767).astype("<i2").tobytes())
    print("COZMO_CLIP_SOUND_OK %s %d sounds, %.1f s" % (out, len(parts), length / RATE))
    return 0


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:3]))
