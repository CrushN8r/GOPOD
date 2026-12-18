"""A Cozmo's stay-connected helper - its wake call. Runs on the machine joined to the Cozmo's Wi-Fi
(the T95 for Cozmo 1, the laptop for Cozmo 2), keeps the Cozmo connected and awake, and does what
GOPOD asks, one thing at a time.

  python3 cozmo_keep.py serve        the helper: connects, stays connected, reconnects if dropped
  python3 cozmo_keep.py status       "COZMO_UP battery 4.20 V" / "COZMO_DOWN ..." (exit 1) / no helper (exit 2)
  python3 cozmo_keep.py play < wav   plays a 22,050 Hz mono 16-bit WAV from stdin
  python3 cozmo_keep.py nod | arm    the Vectors' head nod / arm lift (their test moves)
  python3 cozmo_keep.py nod1 S H     a song's nod (speed, hold); arm1 S H - a song's arm cue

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
# with stepped corners, a dark ring inside it, a dark pupil with two shines.
EYE_W, EYE_H, EYE_LEFTS, EYE_TOP = 50, 26, (10, 68), 3
EYE_LOOK_X, EYE_LOOK_Y, EYE_DRIFT = 6, 2, 3  # how far the pupils look; how far the pair drifts
EYE_STEPS, EYE_HOLD, EYE_BLINK_ONE_IN = 4, (15, 75), 3  # frames (30 a second): a glance, a pause


def eyes_picture(look=(0, 0), drift=0, open_=1.0):
    from PIL import Image, ImageDraw
    im = Image.new("1", (128, 32), 0)
    d = ImageDraw.Draw(im)

    def stepped(x1, y1, x2, y2, sx, sy, fill):  # a box with two steps at each corner
        for i, j in ((2, 0), (1, 1), (0, 2)):
            if y2 - j * sy >= y1 + j * sy:
                d.rectangle((x1 + i * sx, y1 + j * sy, x2 - i * sx, y2 - j * sy), fill=fill)

    high = max(2, round(EYE_H * open_))
    for left in EYE_LEFTS:
        x1, y1 = left + drift, EYE_TOP + (EYE_H - high) // 2
        x2, y2 = x1 + EYE_W - 1, y1 + high - 1
        if high < 12:  # nearly shut: a bar
            d.rectangle((x1, y1, x2, y2), fill=1)
            continue
        stepped(x1, y1, x2, y2, 3, 1, 1)
        stepped(x1 + 3, y1 + 2, x2 - 3, y2 - 2, 3, 1, 0)
        stepped(x1 + 6, y1 + 3, x2 - 6, y2 - 3, 3, 1, 1)
        if high < 20:
            continue
        px, py = x1 + 14 + look[0], y1 + 7 + look[1]
        stepped(px, py, px + 21, py + 11, 3, 1, 0)
        d.rectangle((px + 4, py + 2, px + 9, py + 4), fill=1)
        d.rectangle((px + 14, py + 8, px + 16, py + 9), fill=1)
    return im


def eyes():  # one picture per frame, or None to keep the last one: glance, pause, sometimes blink
    import random
    look, drift = (0, 0), 0
    yield eyes_picture()
    while True:
        to = (random.randint(-EYE_LOOK_X, EYE_LOOK_X), random.randint(-EYE_LOOK_Y, EYE_LOOK_Y))
        to_drift = random.randint(-EYE_DRIFT, EYE_DRIFT)
        for i in range(1, EYE_STEPS + 1):
            at = i / EYE_STEPS
            yield eyes_picture(tuple(round(a + (b - a) * at) for a, b in zip(look, to)), round(drift + (to_drift - drift) * at))
        look, drift = to, to_drift
        for _ in range(random.randint(*EYE_HOLD)):
            yield None
        if random.randrange(EYE_BLINK_ONE_IN) == 0:
            for open_ in (0.6, 0.1, 0.1, 0.6, 1.0):
                yield eyes_picture(look, drift, open_)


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
                if cli is None:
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
            if what == "status":
                print("COZMO_NO_HELPER")
                sys.exit(2)
            import pycozmo
            with pycozmo.connect(enable_procedural_face=True, log_level="WARNING") as cli:
                cli.anim_controller.face_generator = eyes()
                cli.wait_for_robot()
                time.sleep(0.5)
                reply = do(cli, what, arg)
        print(reply)
        sys.exit(1 if reply.startswith("COZMO_DOWN") else 0)
    finally:
        if wav:
            os.unlink(wav)


if __name__ == "__main__":
    main()
