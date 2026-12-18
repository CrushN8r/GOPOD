"""A Cozmo's stay-connected helper - its wake call. Runs on the machine joined to the Cozmo's Wi-Fi
(the T95 for Cozmo 1, the laptop for Cozmo 2), keeps the Cozmo connected and awake, and does what
GOPOD asks, one thing at a time.

  python3 cozmo_keep.py serve        the helper: connects, stays connected, reconnects if dropped
  python3 cozmo_keep.py status       "COZMO_UP battery 4.20 V" / "COZMO_DOWN ..." (exit 1) / no helper (exit 2)
  python3 cozmo_keep.py play < wav   plays a 22,050 Hz mono 16-bit WAV from stdin
  python3 cozmo_keep.py nod | arm    the Vectors' head nod / arm lift (their test moves)
  python3 cozmo_keep.py nod1 S H     a song's nod (speed, hold); arm1 S H - a song's arm cue
  python3 cozmo_keep.py look L [N]   its eyes' look (for N seconds, then neutral); looks - every look's name

play, nod and arm go through the helper when it's running, else connect on their own."""
import os
import socket
import sys
import tempfile
import threading
import time

SOCK = os.path.join(tempfile.gettempdir(), "gopod_cozmo_keep.sock")
VOLUME = 65535  # 0..65535, loudest

# The Vectors' test moves (run_robot_control_song_001.py), same speeds and holds.
NOD_SPEED, NOD_LEAD_IN_SPEED, NOD_LEG = 3, 2, 0.36
NOD = [(0, 0.3), (NOD_LEAD_IN_SPEED, 0.3), (0, 0.4), (-NOD_SPEED, NOD_LEG), (NOD_SPEED, NOD_LEG), (0, 0.5),
       (-NOD_SPEED, NOD_LEG), (NOD_SPEED, NOD_LEG), (0, 0.6)]
ARM_UP_MM = 55.0
ARM = [("rest", 0.3), ("up", 0.6), ("up", 1.2), ("rest", 0.8)]


def do(cli, what, arg=()):
    import pycozmo
    if what == "play":
        cli.set_volume(VOLUME)
        cli.play_audio(arg[0])
        cli.wait_for(pycozmo.event.EvtAudioCompleted, timeout=120)
    elif what == "nod":
        for speed, hold in NOD:
            cli.move_head(float(speed))
            time.sleep(hold)
        cli.move_head(0.0)
    elif what == "arm":
        for where, hold in ARM:
            cli.set_lift_height(ARM_UP_MM if where == "up" else pycozmo.MIN_LIFT_HEIGHT.mm)
            time.sleep(hold)
    elif what == "nod1":  # a song's nod: one down, one up - the Vectors' run_nod, its speed and hold
        speed, hold = float(arg[0]), float(arg[1])
        cli.move_head(-speed)
        time.sleep(hold)
        cli.move_head(speed)
        time.sleep(hold)
        cli.move_head(0.0)
    elif what == "arm1":  # a song's arm cue: up, then down, each for the hold at the speed - the Vectors' run_arm_cue
        speed, hold = float(arg[0]), float(arg[1])
        cli.move_lift(speed)
        time.sleep(hold)
        cli.move_lift(-speed)
        time.sleep(hold)
        cli.move_lift(0.0)
    else:
        raise ValueError("no such move: " + what)
    return "COZMO_%s_OK battery %.2f V" % (what.upper(), cli.battery_voltage)


# The eyes, at the Cozmo's screen size (128 x 32, each line shown double height): a white square eye
# with stepped corners, a dark ring inside it, a dark pupil with two shines. A look changes the eye's
# size (w, h), its lids - the lines each covers at the outer and inner end (up, low) - a smile's
# cheek, where the pupil rests (look) and how far it wanders (glance), and its pace (hold: frames
# between glances; blink: one glance in N; shut: frames the eyes stay shut).
EYE = {"w": 50, "h": 26, "up": (0, 0), "low": (0, 0), "cheek": 0, "look": (0, 0), "dy": 0,
       "glance": (6, 2), "hold": (15, 75), "blink": 3, "shut": 2}
LOOKS = {  # one eye's changes, or (left, right)
    "neutral": {},
    "happy": {"w": 54, "cheek": 9, "look": (0, -2), "glance": (3, 0)},
    "excitement": {"w": 54, "h": 32, "look": (0, -1), "glance": (3, 1), "hold": (8, 40)},
    "looking": {"glance": (8, 3), "hold": (20, 40)},
    "blink": {"glance": (0, 0), "hold": (10, 20), "blink": 1},
    "squint": {"up": (6, 6), "low": (6, 6), "glance": (5, 0)},
    "sleepy": {"up": (15, 13), "h": 24, "dy": 1, "look": (0, 3), "glance": (2, 0), "hold": (60, 120), "blink": 1, "shut": 24},
    "bored": {"up": (11, 11), "look": (6, 2), "glance": (2, 0), "hold": (45, 120)},
    "skeptical": ({"up": (3, 3), "look": (5, 0), "glance": (2, 0)}, {"up": (12, 12), "low": (3, 3), "look": (5, 1), "glance": (2, 0)}),
    "annoyed": {"up": (5, 14), "low": (3, 3), "look": (0, 1), "glance": (2, 0)},
    "confused": ({"w": 52, "h": 30, "look": (2, -2), "glance": (2, 1)}, {"w": 44, "h": 18, "dy": 3, "look": (-3, 1), "glance": (2, 1)}),
    "sad": {"up": (13, 3), "h": 24, "dy": 1, "look": (0, 3), "glance": (2, 0), "hold": (45, 100)},
    "alert": {"w": 52, "h": 28, "look": (0, -1), "glance": (8, 1), "hold": (3, 12), "blink": 8},
}
LOOK_WORDS = {"idle": "neutral", "amazement": "excitement", "half-blink": "squint", "tired": "sleepy", "side-eye": "skeptical",
              "focused": "annoyed", "scanning": "alert"}
EYE_DRIFT, EYE_STEPS = 3, 4  # how far the pair drifts; frames (30 a second) a glance takes
LOOK = {"name": "neutral", "until": 0.0}  # the look now; until: back to neutral then (0: it stays)


def look_now():
    if LOOK["until"] and time.time() > LOOK["until"]:
        LOOK["name"], LOOK["until"] = "neutral", 0.0
    return LOOK["name"]


def set_look(arg):
    name = arg[0].lower() if arg else ""
    name = LOOK_WORDS.get(name, name)
    if name not in LOOKS:
        return "COZMO_NO_LOOK %s - one of: %s" % (name, " ".join(LOOKS))
    LOOK["name"], LOOK["until"] = name, time.time() + float(arg[1]) if len(arg) > 1 else 0.0
    return "COZMO_LOOK_OK " + name


def look_eyes(name):
    look = LOOKS[name]
    return [{**EYE, **one} for one in (look if isinstance(look, tuple) else (look, look))]


def eyes_picture(name="neutral", at=(0.0, 0.0), drift=0, open_=1.0):
    """at: where in its glance the pupil is, -1 to 1 across and down."""
    from PIL import Image, ImageDraw
    im = Image.new("1", (128, 32), 0)
    d = ImageDraw.Draw(im)

    def stepped(x1, y1, x2, y2, fill):  # a box with two steps at each corner
        for i, j in ((2, 0), (1, 1), (0, 2)):
            if y2 - j >= y1 + j:
                d.rectangle((x1 + i * 3, y1 + j, x2 - i * 3, y2 - j), fill=fill)

    for side, e in enumerate(look_eyes(name)):
        w, h = e["w"], max(2, round(e["h"] * open_))
        cx, cy = (35, 93)[side] + drift, 16 + e["dy"]
        x1, y1 = cx - w // 2, cy - h // 2
        x2, y2 = x1 + w - 1, y1 + h - 1
        if h < 12:  # nearly shut: a bar, where the lids meet
            down = (sum(e["up"]) - sum(e["low"])) // 4
            y1, y2 = y1 + down, y2 + down
            d.rectangle((x1, y1, x2, y2), fill=1)
            continue
        stepped(x1, y1, x2, y2, 1)
        stepped(x1 + 3, y1 + 2, x2 - 3, y2 - 2, 0)
        stepped(x1 + 6, y1 + 3, x2 - 6, y2 - 3, 1)
        if h < 18:
            continue
        pw, ph = (22, 12) if h >= 24 else (18, 9)
        px = cx - pw // 2 + e["look"][0] + round(at[0] * e["glance"][0])
        py = cy - ph // 2 + e["look"][1] + round(at[1] * e["glance"][1])
        stepped(px, py, px + pw - 1, py + ph - 1, 0)
        d.rectangle((px + 4, py + 2, px + 9, py + 4), fill=1)
        d.rectangle((px + pw - 8, py + ph - 4, px + pw - 6, py + ph - 3), fill=1)
        if open_ < 1:  # on its way shut: no lids of its own
            continue
        for lid, edge, beyond in (("up", y1, -1), ("low", y2, 32)):
            if not any(e[lid]):
                continue
            a, b = e[lid] if side == 0 else e[lid][::-1]  # outer, inner -> left, right
            a, b = (edge + a, edge + b) if lid == "up" else (edge - a, edge - b)
            d.polygon([(x1 - 1, beyond), (x2 + 1, beyond), (x2 + 1, b), (x1 - 1, a)], fill=0)
            d.line((x1 + 2, a, x2 - 2, b), fill=1, width=2)
        if e["cheek"]:
            d.rectangle((x1, y2 - 2, x2, 31), fill=0)
            d.ellipse((x1, y2 - e["cheek"], x2, y2 + e["cheek"]), fill=0)
            d.arc((x1, y2 - e["cheek"], x2, y2 + e["cheek"]), 190, 350, fill=1, width=2)
    return im


def eyes():
    """one picture per frame, or None to keep the last one: glance, pause, sometimes blink - in the look now."""
    import random
    at, drift, shown = (0.0, 0.0), 0, None
    while True:
        name = look_now()
        e = look_eyes(name)[0]
        if name != shown:
            shown = name
            yield eyes_picture(name, at, drift)
        to, to_drift = (random.uniform(-1, 1), random.uniform(-1, 1)), random.randint(-EYE_DRIFT, EYE_DRIFT)
        for i in range(1, EYE_STEPS + 1):
            part = i / EYE_STEPS
            yield eyes_picture(name, tuple(a + (b - a) * part for a, b in zip(at, to)), round(drift + (to_drift - drift) * part))
        at, drift = to, to_drift
        for _ in range(random.randint(*e["hold"])):
            if look_now() != name:
                break
            yield None
        if look_now() == name and random.randrange(e["blink"]) == 0:
            half = [] if any(e["up"]) else [0.6]  # lids already part shut close straight down
            for open_ in (*half, *[0.1] * e["shut"], *half, 1.0):
                yield eyes_picture(name, at, drift, open_)


def connect():
    import pycozmo
    cli = pycozmo.Client(enable_procedural_face=True)  # a Cozmo only shows what it is sent
    cli.anim_controller.face_generator = eyes()
    cli.start()
    cli.connect()
    cli.wait_for_robot(timeout=15)  # the robot finishes starting up first, so the first move is not dropped
    time.sleep(0.5)
    return cli


def serve():
    import logging
    logging.getLogger("pycozmo").setLevel(logging.WARNING)
    try:
        os.unlink(SOCK)
    except FileNotFoundError:
        pass
    srv = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    srv.bind(SOCK)
    os.chmod(SOCK, 0o600)
    srv.listen(4)
    state = {"cli": None, "err": "starting"}
    lock = threading.Lock()

    def keep():  # connect, and reconnect when the Cozmo drops off
        while True:
            with lock:
                cli = state["cli"]
                alive = cli is not None and time.time() - getattr(cli, "_gopod_seen", 0) < 20
                if cli is not None and not alive:
                    print(time.strftime("%H:%M:%S") + " COZMO_KEEP dropped - no word from the Cozmo for 20 s", flush=True)
                    try:
                        cli.disconnect()
                        cli.stop()
                    except Exception:  # noqa: BLE001
                        pass
                    state["cli"] = None
                if state["cli"] is None:
                    try:
                        cli = connect()
                        cli._gopod_seen = time.time()
                        cli.add_handler(__import__("pycozmo").event.EvtRobotStateUpdated,
                                        lambda c, *a, **k: setattr(c, "_gopod_seen", time.time()))
                        state["cli"], state["err"] = cli, ""
                        print(time.strftime("%H:%M:%S") + " COZMO_KEEP connected", flush=True)
                    except Exception as e:  # noqa: BLE001
                        state["err"] = str(e) or type(e).__name__
                        print(time.strftime("%H:%M:%S") + " COZMO_KEEP not connected: " + state["err"], flush=True)
            time.sleep(5)

    threading.Thread(target=keep, daemon=True).start()
    while True:
        conn, _ = srv.accept()
        with conn:
            data = b""
            while b"\n" not in data:
                chunk = conn.recv(4096)
                if not chunk:
                    break
                data += chunk
            line, _, _ = data.partition(b"\n")
            what, *arg = line.decode().strip().split(" ")
            with lock:
                cli = state["cli"]
                if what == "look":
                    reply = set_look(arg)
                elif cli is None:
                    reply = "COZMO_DOWN " + state["err"]
                elif what == "status":
                    reply = "COZMO_UP battery %.2f V" % cli.battery_voltage
                else:
                    try:
                        reply = do(cli, what, arg)
                    except Exception as e:  # noqa: BLE001 - drop it; keep() reconnects
                        reply = "COZMO_DOWN " + (str(e) or type(e).__name__)
                        cli._gopod_seen = 0
            conn.sendall((reply + "\n").encode())


def ask(line):
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(150)
    s.connect(SOCK)
    s.sendall((line + "\n").encode())
    out = b""
    while not out.endswith(b"\n"):
        chunk = s.recv(4096)
        if not chunk:
            break
        out += chunk
    return out.decode().strip()


def main():
    what = sys.argv[1] if len(sys.argv) > 1 else "status"
    if what == "serve":
        serve()
        return
    if what == "looks":
        print(" ".join(LOOKS))
        return
    wav = None
    arg = sys.argv[2:]
    if what == "play":
        fd, wav = tempfile.mkstemp(suffix=".wav", prefix="gopod_cozmo_")
        with os.fdopen(fd, "wb") as f:
            f.write(sys.stdin.buffer.read())
        arg = [wav]
    try:
        try:
            reply = ask(" ".join([what] + arg))
        except (FileNotFoundError, ConnectionRefusedError):
            if what in ("status", "look"):
                print("COZMO_NO_HELPER")
                sys.exit(2)
            import pycozmo
            with pycozmo.connect(enable_procedural_face=True, log_level="WARNING") as cli:
                cli.anim_controller.face_generator = eyes()
                cli.wait_for_robot()
                time.sleep(0.5)
                reply = do(cli, what, arg)
        print(reply)
        sys.exit(1 if reply.startswith(("COZMO_DOWN", "COZMO_NO_LOOK")) else 0)
    finally:
        if wav:
            os.unlink(wav)


if __name__ == "__main__":
    main()
