"""A Cozmo's stay-connected helper - its wake call. Runs on the machine joined to the Cozmo's Wi-Fi
(the T95 for Cozmo 1, the laptop for Cozmo 2), keeps the Cozmo connected and awake, and does what
GOPOD asks, one thing at a time.

  python3 cozmo_keep.py serve        the helper: connects, stays connected, reconnects if dropped
  python3 cozmo_keep.py status       "COZMO_UP battery 4.20 V" (", on the charger", ", charging") / "COZMO_DOWN ..." (exit 1) / no helper (exit 2)
  python3 cozmo_keep.py play [M] < wav   plays a 22,050 Hz mono 16-bit WAV from stdin; M: the mouth's shapes
                                     through it, one letter each (R M F A E O L T), evenly spaced
  python3 cozmo_keep.py mouth [M]    shows those mouth shapes in silence, 1.5 s each (all eight)
  python3 cozmo_keep.py nod | arm    the Vectors' head nod / arm lift (their test moves)
  python3 cozmo_keep.py nod1 S H     a song's nod (speed, hold); arm1 S H - a song's arm cue
  python3 cozmo_keep.py swivel V S   turns on the spot: the left track's mm/s, seconds
  python3 cozmo_keep.py anim F C     the Cozmo app's own animation C, from anims/F.bin, played fully;
                                     anim F C CUT LEN [DEG] - only up to its head move at CUT ms, all
                                     timed evenly to last LEN ms, that move ending on DEG;
                                     a last - : a sound on stdin starts with it;
                                     anim_ready F C [CUT LEN [DEG]] - made ready, not played
  python3 cozmo_keep.py explore S [H B]  explores for S seconds, on its own: looks around, short drives and
                                     swivels, backs away from an edge; lets go of the cubes it holds first, so every
                                     cube shows up. Hungry (a meal is due: H, its meal hours, "7,12,17"), the Cozmo
                                     app's own feeding (anims/anim_energy_*): it asks for food and searches; a cube
                                     that shows up comes in dark, charges up on its own (cyan), Cozmo eats it as it
                                     drains; B cubes (3) are a meal. Full, cubes stay dark. At the end it goes home
                                     (back where it started, onto the charger); explore_stop: it stops where it is
  python3 cozmo_keep.py explore S H B N  the same, hungry until it has eaten N cubes, whatever the hour
  python3 cozmo_keep.py explore_status   "COZMO_EXPLORE_STATUS_OK exploring|going home|done, home, ate N cubes"
  python3 cozmo_keep.py home         ends the explore: it goes home
  python3 cozmo_keep.py cube N on|off  its cube N (by factory id) solid cyan, or dark; cube count - how many it has
  python3 cozmo_keep.py snap         one camera picture, its head level (looking ahead): snap.jpg here
  python3 cozmo_keep.py seecube      its cubes lit cyan, its camera on 3 s: is a lit cube in sight, and how near
                                     (no wheels, no head); the picture: seecube.jpg here. Feeding uses the same: it
                                     turns until it sees the charging cube, then drives up to it (SEE)
  python3 cozmo_keep.py docklook     no wheels: is its charger's icon in sight, how far, square on or slanted (dock.jpg here)
  python3 cozmo_keep.py dockstep [N] one look and its move (N of them), no backing on: what it saw and did
  python3 cozmo_keep.py dock         placed in front of its charger, facing it more or less: it finds the icon, lines up
                                     square in short legs, turns round and backs on (missed: out and again), then sleeps
  python3 cozmo_keep.py meals [H B]  "COZMO_MEALS_OK 1 of 3 today, hungry, 2 bites of 3" (meals.json here)
  python3 cozmo_keep.py cubes P [C]  its cubes' lights: off, food (solid blue), a colour (CUBE_COLOURS),
                                     blink C or spin C (one corner going round); finds its cubes first
  python3 cozmo_keep.py sleep [C [S]]  to sleep now: head down, eyes shut; C: it snores (anims/C.wav) in a sleeping
                                     Vector's bouts (S: JSON volume/wait/bout/gap), not while it peeks, until its next command
  python3 cozmo_keep.py wake         awake: head up, eyes open, no snoring
  python3 cozmo_keep.py look L [N]   its face's look (for N seconds, then neutral); looks - every look's name
  python3 cozmo_keep.py release      lets go of the Cozmo, for a phone's Cozmo app, until:
  python3 cozmo_keep.py back         connects to it again

play, nod and arm go through the helper when it's running, else connect on their own."""
import array
import collections
import os
import re
import socket
import sys
import tempfile
import threading
import time
import wave

SOCK = os.path.join(tempfile.gettempdir(), "gopod_cozmo_keep.sock")
RELEASED = os.path.join(os.path.dirname(os.path.abspath(__file__)), "released")  # this file here: the Cozmo is let go
VOLUME = 65535  # 0..65535, loudest
LOUDNESS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "volume")  # cozmos.volume, put here with this file


def loudness():
    """how loud its lines and clip sounds play, 0..1 (cozmos.volume in the settings); full when it isn't set."""
    try:
        with open(LOUDNESS) as f:
            return min(1.0, max(0.0, float(f.read().strip())))
    except (OSError, ValueError):
        return 1.0

# The Vectors' test moves (run_robot_control_song_001.py), same speeds and holds.
NOD_SPEED, NOD_LEAD_IN_SPEED, NOD_LEG = 3, 2, 0.36
NOD = [(0, 0.3), (NOD_LEAD_IN_SPEED, 0.3), (0, 0.4), (-NOD_SPEED, NOD_LEG), (NOD_SPEED, NOD_LEG), (0, 0.5),
       (-NOD_SPEED, NOD_LEG), (NOD_SPEED, NOD_LEG), (0, 0.6)]
ARM_UP_MM = 55.0
ARM = [("rest", 0.3), ("up", 0.6), ("up", 1.2), ("rest", 0.8)]


FRAME = 1000 / 30  # a Cozmo's frame, ms
READY = {}  # animations made ready to play: (file, clip) -> its frames, each (picture or None, [moves])


def animation(name, clip, cut=None, length=None, end=None):
    """a clip from anims/, frame by frame, as it is - or only up to its head move at cut ms (played to its end), every
    time and move stretched or squeezed evenly so it lasts length ms; end: the angle that last head move goes to."""
    if (name, clip, cut, length, end) not in READY:
        from pycozmo import anim, anim_encoder
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "anims", os.path.basename(name) + ".bin")
        if not os.path.exists(path):
            return None
        found = next(c for c in anim_encoder.AnimClips.from_fb_file(path).clips if c.name == clip)
        moments = anim.PreprocessedClip.from_anim_clip(found).keyframes
        if cut:
            last = [m for m in moments.get(cut, []) if type(m).__name__ == "AnimHead"]
            upto = cut + (last[0].duration_ms if last else 0)
            if last and end is not None:
                last[0].angle_deg = end
            even = length / upto
            moments = {at * even: moves for at, moves in moments.items() if at <= cut or at < upto}
            for moves in moments.values():
                for m in moves:
                    if hasattr(m, "duration_ms"):
                        m.duration_ms = round(m.duration_ms * even)
        frames = [[None, []] for _ in range(round(max(moments) / FRAME) + 1)]
        for at in sorted(moments):
            frame = frames[round(at / FRAME)]
            for move in moments[at]:
                if type(move).__name__ == "DisplayImage":
                    frame[0] = move
                else:
                    frame[1].append(move)
        READY[(name, clip, cut, length, end)] = frames
    return READY[(name, clip, cut, length, end)]


WHEELS = ("AnimBody", "DriveWheels", "RecordHeading", "TurnToRecordedHeading")  # a clip's drives and turns


def play_animation(cli, frames):
    """the frames on their own times (PyCozmo's player waits twice between them: half speed). Only the
    face and moves are queued, never the sound: a sound it is playing goes on with the clip. On its
    charger the clip's wheel moves are left out, so it stays on; head, lift and face still play."""
    from pycozmo import protocol_encoder as p
    from pycozmo.robot import RobotStatusFlag as flag
    docked = bool(cli.robot_status & flag.IS_ON_CHARGER)
    q = cli.anim_controller.queue
    with q.lock:
        q.image_queue.clear()  # a clip still playing ends here; its sound queue is left alone
        q.pkt_queue.clear()
        q.image_queue.append(None)
        q.pkt_queue.append((p.StartAnimation(anim_id=1),))
        for picture, moves in frames:
            q.image_queue.append(picture)
            q.pkt_queue.append([m for m in moves if not (docked and type(m).__name__ in WHEELS)])
        q.image_queue.append(None)
        q.pkt_queue.append((p.EndAnimation(),))
    show = cli.anim_controller
    time.sleep((len(frames) + 2) * FRAME / 1000)
    show.playing_animation = False  # its own eyes again, even if the Cozmo never said it was done
    SHOW["redraw"] = True  # its face drawn again now: a ball it was showing (show) comes straight back


EXPLORE = {"stop": threading.Event(), "thread": None, "eaten": 0, "state": "", "home": False}
MEALS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "meals.json")  # today's meals and bites
MEAL_HOURS, BITES = "7,12,17", 3


def meals(hours=MEAL_HOURS, bites=BITES, ate=0):
    """today's meals: (meals eaten, meals due by now, bites into this one) - ate: bites to add first."""
    import json
    today = time.strftime("%Y-%m-%d")
    try:
        with open(MEALS) as f:
            m = json.load(f)
    except (OSError, ValueError):
        m = {}
    if m.get("day") != today:
        m = {"day": today, "meals": 0, "bites": 0}
    due = sum(1 for h in str(hours).split(",") if h.strip() and time.localtime().tm_hour >= int(h))
    if ate and m["meals"] < due:
        m["bites"] += ate
        if m["bites"] >= int(bites):
            m["meals"], m["bites"] = m["meals"] + 1, 0
        with open(MEALS, "w") as f:
            json.dump(m, f)
    return m["meals"], due, m["bites"]


def meals_line(hours=MEAL_HOURS, bites=BITES):
    eaten, due, bit = meals(hours, bites)
    count = len([h for h in str(hours).split(",") if h.strip()])
    hungry = "hungry, %d bite%s of %s" % (bit, "" if bit == 1 else "s", bites) if eaten < due else "full"
    return "%d of %d today, %s" % (eaten, count, hungry)


SEE = {"near": 0.45, "last": 40.0, "turn": 0.25, "most": 0.5, "speed": 40.0, "across": 1.0,
       "head_far": 0.1, "head_near": -0.25, "head_down_at": 0.2, "exposure_ms": 20, "gain": 1.5,
       "colour": False, "striped": 0.03}  # the cube close enough (its width, of the
# picture's), then the last mm straight on; a look's small swivel (radians), either way in turn, as far as most from
# where it faced (no wide turns); the approach's speed (mm/s); the picture's
# width (radians); its head looking for a far cube, and down for a near one once the cube is that wide; the
# camera's fixed exposure (ms) and gain while it looks (its own again after); black and white; a picture with more
# than this share of striped columns is broken, skipped. Colour pictures can come rolled up or down: across and width only.
CAMERA = {"picture": None, "at": 0.0}


def camera(cli, on=True, fixed=True):
    """its camera (black and white unless SEE colour): the newest picture kept in CAMERA; fixed: SEE's
    exposure and gain (a blink's two pictures alike), else its own."""
    import pycozmo

    def picture(c, image):
        CAMERA["picture"], CAMERA["at"] = image, time.time()
    if on:
        CAMERA["picture"] = None
        cli.add_handler(pycozmo.event.EvtNewRawCameraImage, picture)
        CAMERA["handler"] = picture
        cli.enable_camera(enable=True, color=SEE["colour"])  # black and white: PyCozmo puts colour pictures together wrong
        from pycozmo import protocol_encoder as p
        if fixed:
            cli.conn.send(p.SetCameraParams(gain=SEE["gain"], exposure_ms=SEE["exposure_ms"], auto_exposure_enabled=False))
    else:
        from pycozmo import protocol_encoder as p
        cli.conn.send(p.SetCameraParams(auto_exposure_enabled=True))
        cli.enable_camera(enable=False)
        if CAMERA.get("handler"):
            cli.del_handler(pycozmo.event.EvtNewRawCameraImage, CAMERA.pop("handler"))


CUBE_HSV = [((40, 60, 60), (105, 255, 255)), ((0, 0, 200), (180, 70, 255))]  # a lit cube's cyan, as this camera
# shows it: green to cyan, or white where its light is too bright for the camera
# a piece this many pixels or more, this solid, this near square; brighter by this much lit than dark
CUBE_PIECE = {"px": 12, "fill": 0.30, "long": 4.0, "brighter": 35, "most": 0.08}


def lit_cube(dark, lit):
    """the cube, from two pictures as it stood still - its lights off, then on: the piece that lit up, in the
    cube's colour (CUBE_HSV). (across, -0.5 left to 0.5 right; its width and its bottom, of the picture's),
    or None. Specks dropped, its corners joined into one piece; too small, too hollow or too long (a stripe)
    isn't a cube; most of the picture changing is a bad picture, not a cube."""
    import cv2
    import numpy as np
    if dark is None or lit is None:
        return None
    a, b = np.array(dark.convert("RGB")), np.array(lit.convert("RGB"))
    if a.shape != b.shape:
        return None
    up = cv2.cvtColor(b, cv2.COLOR_RGB2GRAY).astype(np.int16) - cv2.cvtColor(a, cv2.COLOR_RGB2GRAY).astype(np.int16)
    mask = (up > CUBE_PIECE["brighter"]).astype(np.uint8) * 255
    if np.count_nonzero(mask) > CUBE_PIECE["most"] * mask.size:
        return None
    hsv = cv2.cvtColor(b, cv2.COLOR_RGB2HSV)
    if np.percentile(hsv[:, :, 1], 90) > 25:  # a colour picture: lit up, and the cube's colour (near its bright middle)
        colour = np.zeros(mask.shape, np.uint8)
        for lo, hi in CUBE_HSV:
            colour |= cv2.inRange(hsv, lo, hi)
        mask &= cv2.dilate(colour, np.ones((3, 3), np.uint8))
    mask = cv2.morphologyEx(mask, cv2.MORPH_OPEN, np.ones((2, 2), np.uint8))  # specks gone
    mask = cv2.morphologyEx(mask, cv2.MORPH_CLOSE, np.ones((7, 7), np.uint8))  # its corners as one piece
    corners = []  # its lit corners: each piece that passes
    for c in cv2.findContours(mask, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)[-2]:
        area = cv2.contourArea(c)
        (cx, cy), (rw, rh), _ = cv2.minAreaRect(c)
        if area < CUBE_PIECE["px"] or area / max(1.0, rw * rh) < CUBE_PIECE["fill"]:
            continue
        if max(rw, rh) / max(1.0, min(rw, rh)) > CUBE_PIECE["long"]:
            continue
        corners.append((area, cv2.boundingRect(c)))
    if not corners:
        return None
    big = max(corners)[1]  # the brightest corner, and the others near it: the one cube
    near = [r for _, r in corners if abs((r[0] + r[2] / 2) - (big[0] + big[2] / 2)) < 3 * max(big[2], big[3], 12)]
    x0, y0 = min(r[0] for r in near), min(r[1] for r in near)
    x1, y1 = max(r[0] + r[2] for r in near), max(r[1] + r[3] for r in near)
    width, height = b.shape[1], b.shape[0]
    return ((x0 + x1) / 2 / width - 0.5, (x1 - x0) / width, y1 / height)


def broken(picture):
    """a picture PyCozmo put together wrong: a band of stripes (each row unlike the one above, down whole
    columns) - more than SEE striped of its columns."""
    import numpy as np
    g = np.array(picture.convert("L")).astype(np.int16)
    return (np.abs(np.diff(g, axis=0)).mean(axis=0) > 25).mean() > SEE["striped"]


def newest_picture(after, seconds=1.0):
    """the first whole picture taken after that time (a broken one skipped), or None."""
    end, seen = time.time() + seconds, after
    while time.time() < end:
        if CAMERA["picture"] is not None and CAMERA["at"] > seen:
            seen = CAMERA["at"]
            if not broken(CAMERA["picture"]):
                return CAMERA["picture"]
        time.sleep(0.03)
    return None


def blink_look(cli, slots, tries=2):
    """standing still: each cube's lights off, a picture; on, a picture - the cube that lit up, or None.
    Seen twice running in the same place, to be sure."""
    from pycozmo import protocol_encoder as p
    import pycozmo
    cyan = pycozmo.lights.Color(rgb=CUBE_COLOURS["cyan"]).to_int16()
    last = None
    for _ in range(tries + 1):
        for on in (False, True):
            for slot in slots:
                cli.conn.send(p.CubeId(object_id=slot))
                cli.conn.send(p.CubeLights(states=((p.LightState(on_color=cyan, off_color=cyan) if on else p.LightState()),) * 4))
            time.sleep(0.35)
            picture = newest_picture(time.time(), 1.0)
            if on:
                lit = picture
            else:
                dark = picture
        now = lit_cube(dark, lit)
        CAMERA["pair"] = (dark, lit)
        if now is not None and last is not None and abs(now[0] - last[0]) < 0.12:
            return now
        last = now
    return None


def see_cube(cli):
    """seecube: its cubes blinked, its camera on - is a lit cube in sight, and how near (no wheels, no head);
    the lit picture saved as seecube.jpg here."""
    from pycozmo import protocol_encoder as p
    found = find_cubes(cli, 12.0)
    if not found:
        return "COZMO_SEECUBE_OK no cubes found - tap or shake each cube to wake it"
    cli.set_head_angle(SEE["head_far"])  # level: the cubes' lit tops in sight
    camera(cli)
    try:
        time.sleep(0.8)
        seen = blink_look(cli, found)
        here = os.path.dirname(os.path.abspath(__file__))
        for name, picture in zip(("seecube_dark.jpg", "seecube.jpg"), CAMERA.get("pair") or (None, None)):
            if picture is not None:
                picture.save(os.path.join(here, name))
    finally:
        camera(cli, False)
        for slot in found:
            cli.conn.send(p.CubeId(object_id=slot))
            cli.conn.send(p.CubeLights(states=(p.LightState(),) * 4))
            cli.conn.send(p.ObjectConnect(factory_id=0, object_id=slot))  # let it go: free for either Cozmo
    if CAMERA["picture"] is None:
        return "COZMO_SEECUBE_OK no picture from the camera, %d cube(s) blinked" % len(found)
    if seen is None:
        return "COZMO_SEECUBE_OK no lit cube in sight, %d cube(s) blinked" % len(found)
    return "COZMO_SEECUBE_OK a lit cube %s, %.0f%% of the picture wide (close at %.0f%%)" % (
        "ahead" if abs(seen[0]) < 0.1 else ("left" if seen[0] < 0 else "right"), seen[1] * 100, SEE["near"] * 100)


DOCK = {"going": False, "head": -0.15, "head_low": -0.35, "low_at": 0.9, "icon_mm": 18.0, "fov": 1.0,
        "near_mm": 85.0, "room_mm": 30.0, "centred": 0.05, "square": 0.03, "leg_mm": (10.0, 60.0), "side_mm": (10.0, 60.0),
        "read_w": 0.14, "lean": 0.2, "stripe_mm": 25.0, "speed": 40.0, "scan": (0.25, -0.25, 0.5, -0.5, 0.75, -0.75), "back_s": 9.0, "settle_s": 0.5, "tries": 3, "steps": 40, "most_s": 120.0}
# the dock: its head a little down for the icon (lower once the icon is near the picture's bottom); the icon's
# width (mm) and the picture's width (radians), for how far the charger is; it drives up this near the icon (on
# the charger's back wall: its ramp in front stays clear) and squares up there, backs up this much for room, turns round and backs on. The slant is read once the icon is
# this wide (further off: closer first) - from the ramp's stripe when it's seen (square on, it runs straight down;
# leaning more than this, a step aside of its lean times this, mm), else from the icon's sides. On the charger, it
# backs on this much longer (s), to sit fully on the ramp. Lined up: the icon within this of the middle, its two sides within this of
# each other's height (square on). A forward leg and a step to the side (mm), at this speed (mm/s); the icon not
# seen, it looks these small swivels from where it faced (no wide turns); backing on, at most these seconds;
# this many tries, each so many looks; all of it within so many seconds.


def charger_icon(grey):
    """the charger's icon in a black-and-white picture (a numpy array), near (big) or far (small): a thick
    dark frame round a light middle with the dark battery in it - (across, -0.5 left to 0.5 right; its width
    of the picture's; its tilt, -1 to 1: its left side's height against its right's, + its left side nearer;
    its bottom, of the picture's height; the ramp's stripe's lean, or None), or None."""
    import cv2
    for picture in (grey, cv2.resize(grey, None, fx=2, fy=2, interpolation=cv2.INTER_CUBIC)):  # far: enlarged
        for block in (31, 15, 9):
            found = icon_at(picture, block)
            if found:
                return found[:4] + (stripe_lean(picture, found[4]),)
    return None


def stripe_lean(picture, box):
    """the ramp's stripe, from just under the icon (box: its pixels) down the ramp: how far it leans, across
    for each pixel down (+ down to the right: the Cozmo is left of the charger's middle line), or None."""
    import cv2
    import numpy as np
    h, w = picture.shape
    x, y, bw, bh = box
    cx = x + bw / 2
    x0, x1, y0, y1 = int(max(0, cx - 3 * bw)), int(min(w, cx + 3 * bw)), int(y + bh), int(min(h, y + bh + 3.5 * bh))
    if y1 - y0 < bh:
        return None
    k = max(5, int(bw / 3) | 1)
    near = picture[y0:y1, x0:x1]
    bright = cv2.morphologyEx(near, cv2.MORPH_TOPHAT, cv2.getStructuringElement(cv2.MORPH_RECT, (k, k)))
    mask = (bright > max(12, np.percentile(bright, 93))).astype(np.uint8) * 255
    lines = cv2.HoughLinesP(mask, 1, np.pi / 180, 15, minLineLength=int(0.8 * bh), maxLineGap=int(bh / 3))
    best = None
    for xa, ya, xb, yb in (lines.reshape(-1, 4) if lines is not None else []):  # either OpenCV's shape
        if ya > yb:
            xa, ya, xb, yb = xb, yb, xa, ya
        lean = (xb - xa) / max(1.0, yb - ya)
        if abs(xa + x0 - cx) > 0.6 * bw or ya > 0.6 * bh or abs(lean) > 4:
            continue  # its top just under the icon's middle; not lying flat
        if best is None or yb - ya > best[0]:
            best = (yb - ya, lean)
    return best[1] if best else None


def icon_at(grey, block):
    """the icon at one fineness. Wider than tall, a solid frame; its light middle holds the battery, about
    half the frame's width - a wide solid rectangle with its end (the small bar) to its right. A cube's
    mark isn't that; the charger's black round its white sticker has the whole icon inside: too big."""
    import cv2
    import numpy as np
    h, w = grey.shape
    dark = cv2.adaptiveThreshold(cv2.GaussianBlur(grey, (3, 3), 0), 255, cv2.ADAPTIVE_THRESH_MEAN_C,
                                 cv2.THRESH_BINARY_INV, block, 10)
    cs, tree = cv2.findContours(dark, cv2.RETR_CCOMP, cv2.CHAIN_APPROX_SIMPLE)[-2:]
    if tree is None:
        return None
    tops = [i for i in range(len(cs)) if tree[0][i][3] == -1]
    boxes = {i: cv2.boundingRect(cs[i]) for i in tops}
    best = None
    for i in tops:
        x, y, bw, bh = boxes[i]
        if bw < 0.06 * w or bh < 0.06 * h or not 0.9 <= bw / bh <= 2.0:  # wider than tall, less so seen slanted
            continue
        area = cv2.contourArea(cs[i])
        if area < 0.6 * bw * bh:
            continue
        k, hole = tree[0][i][2], None
        while k != -1:
            if hole is None or cv2.contourArea(cs[k]) > cv2.contourArea(cs[hole]):
                hole = k
            k = tree[0][k][0]
        if hole is None:
            continue
        hx, hy, hw, hh = cv2.boundingRect(cs[hole])
        if not 0.25 <= cv2.contourArea(cs[hole]) / area <= 0.8 or hw < 0.5 * bw or hh < 0.5 * bh:
            continue
        inner = [j for j in tops if j != i and boxes[j][0] >= hx and boxes[j][1] >= hy
                 and boxes[j][0] + boxes[j][2] <= hx + hw and boxes[j][1] + boxes[j][3] <= hy + hh]
        if not inner:
            continue
        j = max(inner, key=lambda j: boxes[j][2] * boxes[j][3])
        bx, by, bbw, bbh = boxes[j]
        if not 0.4 <= bbw / bw <= 0.62 or not 0.25 <= bbh / bh <= 0.5:
            continue
        if not 1.15 <= bbw / bbh <= 2.8 or cv2.contourArea(cs[j]) < 0.75 * bbw * bbh:
            continue
        if bw >= 0.2 * w and not any(boxes[t][0] >= bx + bbw - 2 and boxes[t][2] <= 0.4 * bbh
                                     and 0.3 * bbh <= boxes[t][3] <= 0.95 * bbh
                                     and abs(boxes[t][1] + boxes[t][3] / 2 - (by + bbh / 2)) < 0.25 * bbh for t in inner):
            continue  # its end, the small bar, too small to see from far away
        pts = cs[i][:, 0, :]  # its outline: the height of its left side against its right side's
        left, right = pts[pts[:, 0] <= x + 0.1 * bw], pts[pts[:, 0] >= x + 0.9 * bw]
        hl, hr = float(np.ptp(left[:, 1])), float(np.ptp(right[:, 1]))
        if best is None or bw * bh > best[0]:
            best = (bw * bh, ((x + bw / 2) / w - 0.5, bw / w, (hl - hr) / max(1.0, hl + hr), (y + bh) / h, (x, y, bw, bh)))
    return best[1] if best else None


def dock_look(cli, tries=3):
    """the icon in its camera now (its head where it is): the steadiest of a few pictures, or None."""
    import numpy as np
    seen = []
    for _ in range(tries):
        picture = newest_picture(time.time(), 1.5)
        if picture is not None:
            found = charger_icon(np.array(picture.convert("L")))
            if found:
                seen.append(found)
    if not seen:
        return None
    seen.sort(key=lambda s: s[1])
    return seen[len(seen) // 2]


def dock(cli, steps=0, aim=False):
    """placed in front of its charger, facing it, more or less: it finds the charger's icon with its camera
    (small swivels either way, none wider than DOCK scan), drives up in front of it in short legs - turning to
    centre it, stepping to the side when it sees the charger slanted - and squares up there; then it backs up a
    bit for room, turns round, lifts its lift out of the way and backs on until it's on the charger. Missed: it drives out and tries again.
    On: its lift down, and asleep. steps: only that many looks, each with its move (no backing on) - what it saw
    and did, step by step. aim: no steps aside - the icon centred, it turns exactly round, so it backs straight
    at the middle of the charger's back wall."""
    import math
    import pycozmo
    from pycozmo.robot import RobotStatusFlag as flag
    if cli.robot_status & flag.IS_ON_CHARGER:
        return "COZMO_DOCK_OK already on the charger, battery %.2f V" % cli.battery_voltage
    end = time.time() + DOCK["most_s"]
    start = [cli.pose.rotation.angle_z.radians]  # where it faced: the small swivels go either way from here
    head = [DOCK["head"]]

    def heading():
        return cli.pose.rotation.angle_z.radians

    def turn_to(want, secs=5.0, near=0.04):  # on the spot, by its own sense of where it faces, to within near
        t = time.time() + secs
        while time.time() < t:
            off = (want - heading() + math.pi) % (2 * math.pi) - math.pi
            if abs(off) < near:
                break
            v = max(10.0 if near < 0.04 else 15.0, min(50.0, abs(off) * 60.0))
            cli.drive_wheels(-v if off > 0 else v, v if off > 0 else -v)
            time.sleep(0.03)
        cli.stop_all_motors()
        time.sleep(0.3)

    def drive(mm, want=None):  # straight, holding its heading; - backs
        want = heading() if want is None else want
        v = DOCK["speed"] if mm > 0 else -DOCK["speed"]
        t = time.time() + abs(mm) / DOCK["speed"]
        while time.time() < t:
            off = (want - heading() + math.pi) % (2 * math.pi) - math.pi
            cli.drive_wheels(v - off * 40.0, v + off * 40.0)
            time.sleep(0.03)
        cli.stop_all_motors()
        time.sleep(0.3)

    def look():
        cli.set_head_angle(head[0])
        time.sleep(0.4)
        found = dock_look(cli)
        if found and found[3] > DOCK["low_at"] and head[0] != DOCK["head_low"]:
            head[0] = DOCK["head_low"]  # near the picture's bottom: its head down a little
            return look()
        return found

    def find():  # where it faces, then small swivels either way
        found = look()
        for swing in DOCK["scan"]:
            if found or time.time() > end:
                break
            turn_to(start[0] + swing)
            found = look()
        return found

    def far_mm(width):
        return DOCK["icon_mm"] / max(0.02, width * DOCK["fov"])

    said = []  # what it saw and did, look by look

    def line_up(steps=DOCK["steps"]):  # square in front of the charger, DOCK near_mm away ("" when it is)
        last = None
        for _ in range(steps):
            if time.time() > end:
                return "out of time"
            found = look()
            if found is None and last is not None and last[1] > 0.35:
                drive(-20)  # too near to see it whole: back a little
                last = None
                continue
            if found is None:
                start[0] = heading()
                found = find()
                if found is None:
                    return "the charger's icon isn't in sight - place it facing its charger, a hand's length away"
            last = found
            across, width, tilt, _, lean = found
            far = far_mm(width)
            seen = "icon %+.0f%% across, about %.0f mm away, %s" % (across * 100, far, "stripe lean %+.2f" % lean if lean is not None else "no stripe, sides %+.2f" % tilt)
            if abs(across) > DOCK["centred"]:
                said.append(seen + ": turned to centre it")
                turn_to(heading() - 0.8 * across * DOCK["fov"], near=0.015)  # most of the way: a slip doesn't swing it past
                continue
            if width < DOCK["read_w"] and far > DOCK["near_mm"] * 1.4:
                said.append(seen + ": closer first, to read the slant")
                drive(max(DOCK["leg_mm"][0], min(DOCK["leg_mm"][1], far - DOCK["near_mm"])))
                continue
            if aim:
                off, slant, side = 0.0, False, 0.0
            elif lean is not None:  # the stripe: + it's left of the middle line
                off, slant, side = lean, abs(lean) > DOCK["lean"], abs(lean) * DOCK["stripe_mm"]
            else:  # the icon's sides: + its left side nearer, it's left of the middle line
                off, slant, side = tilt, abs(tilt) > DOCK["square"], abs(tilt) * far * far / (DOCK["icon_mm"] / 2)
            if slant and far <= 0.8 * DOCK["near_mm"]:
                said.append(seen + ": near and slanted, backed off for room")
                drive(-40)
                continue
            if slant:
                side = max(DOCK["side_mm"][0], min(DOCK["side_mm"][1], side))
                facing = heading()
                way = -1 if off > 0 else 1  # left of the charger's middle line: a step right
                said.append(seen + ": stepped %.0f mm %s" % (side, "right" if way < 0 else "left"))
                turn_to(facing + way * math.pi / 2)
                drive(side)
                turn_to(facing)
                continue
            if far > DOCK["near_mm"] * 1.4:
                said.append(seen + ": drove closer")
                drive(max(DOCK["leg_mm"][0], min(DOCK["leg_mm"][1], far - DOCK["near_mm"])))
                continue
            if far < DOCK["near_mm"] * 0.6:
                said.append(seen + ": too near, backed a little")
                drive(-20)
                continue
            said.append(seen + ": lined up")
            return ""
        if last is not None and abs(last[0]) < 2 * DOCK["centred"] and 0.5 * DOCK["near_mm"] < far_mm(last[1]) < 2 * DOCK["near_mm"]:
            said.append("good enough: roughly lined up")
            return ""  # roughly there after all its looks: it goes in anyway
        return "couldn't line up in %d looks" % steps

    DOCK["going"] = True
    camera(cli, fixed=False)
    why = ""
    try:
        cli.set_lift_height(pycozmo.MIN_LIFT_HEIGHT.mm)
        if steps:
            why = line_up(steps)
            return "COZMO_DOCKSTEP_OK %s%s, battery %.2f V" % ("; ".join(said) or "nothing seen", " - " + why if why else "", cli.battery_voltage)
        for attempt in range(1, DOCK["tries"] + 1):
            why = line_up()
            if why:
                break
            drive(-DOCK["room_mm"])  # a little room to turn in
            turn_to(heading() + math.pi)
            cli.set_lift_height(pycozmo.MAX_LIFT_HEIGHT.mm)  # out of the charger's way
            time.sleep(0.5)
            want, t = heading(), time.time() + DOCK["back_s"]
            while time.time() < t and not (cli.robot_status & flag.IS_ON_CHARGER):
                off = (want - heading() + math.pi) % (2 * math.pi) - math.pi
                cli.drive_wheels(-DOCK["speed"] - off * 40.0, -DOCK["speed"] + off * 40.0)
                time.sleep(0.03)
            if cli.robot_status & flag.IS_ON_CHARGER:
                time.sleep(DOCK["settle_s"])  # on: a little further, fully on the ramp
            cli.drive_wheels(0, 0)
            time.sleep(0.5)
            cli.set_lift_height(pycozmo.MIN_LIFT_HEIGHT.mm)
            time.sleep(1.5)  # its lift all the way down before anything else
            if cli.robot_status & flag.IS_ON_CHARGER:
                cli.set_head_angle(NAP["sleep"], **NAP_HEAD)
                return "COZMO_DOCK_OK on the charger (try %d), asleep, battery %.2f V" % (attempt, cli.battery_voltage)
            drive(DOCK["near_mm"] + DOCK["room_mm"] + 30)  # missed: out again, round, and look again
            turn_to(heading() + math.pi)
            start[0] = heading()
            why = "missed the charger %d times" % attempt
    finally:
        cli.drive_wheels(0, 0)  # its wheels only: its lift and head finish their moves
        camera(cli, False)
        DOCK["going"] = False
    return "COZMO_DOCK_FAIL %s, battery %.2f V; its last looks: %s" % (why, cli.battery_voltage, "; ".join(said[-6:]))


def explore(cli, seconds, hours=MEAL_HOURS, bites=BITES, feast=0):
    """free play: looks around, short drives and swivels, backs away from an edge; a pick-up ends it.
    Cubes it holds are let go first, so every cube shows up. Hungry (a meal is due, or feast: until it has
    eaten that many cubes, whatever the hour), the Cozmo app's own feeding plays: it asks for food and
    searches; a cube that shows up is taken in dark and charges up on its own (cyan, pulsing); Cozmo turns
    until its camera sees it, drives up to it, reacts to it full, puts its lift on it and eats it (the cube
    drains) - not seen, it eats where it is - then lets it go so the
    next can come. A meal is the bites; full, cubes stay dark. At the end it goes home: back to where it
    started, and onto the charger if it started on it. explore_stop: it stops where it is; home: it goes home."""
    import math
    import random
    import pycozmo
    from pycozmo import protocol_encoder as p
    from pycozmo.robot import RobotStatusFlag as flag
    stop, edge = EXPLORE["stop"], threading.Event()
    cyan = pycozmo.lights.Color(rgb=CUBE_COLOURS["cyan"]).to_int16()
    dim = pycozmo.lights.Color(rgb=tuple(v * 90 // 255 for v in CUBE_COLOURS["cyan"])).to_int16()
    solid, dark = p.LightState(on_color=cyan, off_color=cyan), p.LightState()
    ready, eaten = [], set()  # cubes found, waiting to be eaten; the ones eaten (factory id)
    EXPLORE.update(eaten=0, state="exploring", home=False)
    start = (cli.pose.position.x, cli.pose.position.y, cli.pose.rotation.angle_z.radians)
    docked = bool(cli.robot_status & flag.IS_ON_CHARGER)

    def say(word):  # its wearer's words (voice/feed_<word>.wav, GOPOD made them in his voice)
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "voice", "feed_%s.wav" % word)
        if os.path.exists(path):
            mouth = path[:-4] + ".mouth"  # its mouth shapes, when GOPOD gave them
            shapes = open(mouth).read().strip() if os.path.exists(mouth) else ""
            do(cli, "play", [path] + ([shapes] if shapes else []))

    def native(name, clip):  # a clip of the Cozmo app's own, played fully
        frames = animation(name, clip)
        if frames:
            play_animation(cli, frames)

    def light(slot, states, turn=0):
        cli.conn.send(p.CubeId(object_id=slot, rotation_period_frames=turn))
        cli.conn.send(p.CubeLights(states=tuple(states)))

    def on_edge(c, state):
        if state:
            cli.stop_all_motors()
            edge.set()

    def on_pickup(c, state):  # picked up: it stops, and the explore ends
        if state:
            cli.stop_all_motors()
            stop.set()

    def hungry():
        if feast:
            return len(eaten) < feast
        done, due, _ = meals(hours, bites)
        return done < due

    def on_cube(c, pkt):  # a cube shows up: not one it ate, a free slot - it's taken
        if pkt.object_type in (p.ObjectType.Block_LIGHTCUBE1, p.ObjectType.Block_LIGHTCUBE2, p.ObjectType.Block_LIGHTCUBE3):
            have = {o["factory_id"] for o in cli.connected_objects.values()}
            free = [n for n in range(4) if n not in cli.connected_objects]
            if pkt.factory_id not in have and pkt.factory_id not in eaten and free and hungry():
                cli.conn.send(p.ObjectConnect(factory_id=pkt.factory_id, object_id=free[0]))

    def on_connected(c, pkt):  # found: a dead cube - dark - waiting its turn
        if pkt.connected:
            light(pkt.object_id, (dark,) * 4)
            if pkt.object_id not in ready:
                ready.append(pkt.object_id)

    def go_to_cube(slot):  # turns, looking (the cube blinked); seen, the app's own "sees it", then up to it in steps
        cli.set_lift_height(pycozmo.MIN_LIFT_HEIGHT.mm)
        cli.set_head_angle(SEE["head_far"])  # level: a far cube's lit top in sight
        time.sleep(0.5)
        seen, facing = blink_look(cli, [slot]), cli.pose.rotation.angle_z.radians
        offsets = [k * sign * SEE["turn"] for k in range(1, int(SEE["most"] / SEE["turn"] + 1e-6) + 1) for sign in (1, -1)]
        for off in offsets:  # small swivels, left and right in turn, never past most
            if seen is not None or stop.is_set():
                break
            turn_to(facing + off, 3.0)
            time.sleep(0.3)
            seen = blink_look(cli, [slot])
        if seen is None:
            return False
        say("see")
        native("anim_energy_cubereact", "anim_energy_cubedown_01")  # sees the cube
        cli.set_head_angle(SEE["head_far"])
        lost, low = 0, False
        for _ in range(25):
            if edge.is_set() or stop.is_set():
                break
            if seen is None:
                lost += 1
                if lost > 3:
                    break
            else:
                lost = 0
                if not low and seen[1] >= SEE["head_down_at"]:  # near: head down, to keep it in sight
                    cli.set_head_angle(SEE["head_near"])
                    low = True
                    time.sleep(0.4)
                    seen = blink_look(cli, [slot], tries=1)
                    continue
                if abs(seen[0]) > 0.05:  # face it: the picture is about a radian across; a small turn at most
                    turn = max(-SEE["turn"], min(SEE["turn"], seen[0] * SEE["across"]))
                    turn_to(cli.pose.rotation.angle_z.radians - turn, 2.0)
                if seen[1] >= SEE["near"]:  # close: the last bit straight on, to its lift
                    wheels(SEE["speed"], SEE["speed"], SEE["last"] / SEE["speed"])
                    return True
                step = max(20.0, min(80.0, 300.0 * (SEE["near"] - seen[1])))  # shorter steps as it gets near
                wheels(SEE["speed"], SEE["speed"], step / SEE["speed"])
            time.sleep(0.3)
            seen = blink_look(cli, [slot], tries=1)
        cli.stop_all_motors()
        edge.clear()
        return False

    def feed(slot):  # the app's own feeding: the cube charges on its own, Cozmo goes to it and eats it
        cli.stop_all_motors()
        # it charges: all four corners cyan, pulsing, so the camera can find it
        light(slot, (p.LightState(on_color=cyan, off_color=dim, on_frames=10, off_frames=10, transition_on_frames=15,
                                  transition_off_frames=15),) * 4)
        camera(cli)
        try:
            found = go_to_cube(slot)
        finally:
            camera(cli, False)
        if not found:  # not in sight: it eats where it is
            native("anim_energy_cubereact", "anim_energy_cubedown_01")
        light(slot, (solid,) * 4)
        native("anim_energy_cubereact", "anim_energy_cubedone_01")  # the cube is full
        native("anim_energy_liftoncube", "anim_energy_liftoncube_01")
        say("yum")
        last = feast and len(eaten) + 1 >= feast
        name, clip = random.choice([("anim_energy_eating_lv1", "anim_energy_eat_02"),
                                    ("anim_energy_eating_lv1_02", "anim_energy_eat_lvl1_03"),
                                    ("anim_energy_eating_lv1_03", "anim_energy_eat_lvl1_08")] if last else
                                   [("anim_energy_eating_lv1", "anim_energy_eat_01"),
                                    ("anim_energy_eating_lv1_03", "anim_energy_eat_lvl1_06"),
                                    ("anim_energy_eating_lv1_03", "anim_energy_eat_lvl1_07")])
        frames = animation(name, clip) or []
        drain = threading.Thread(target=lambda: [time.sleep(len(frames) * FRAME / 5000) or
                                                 light(slot, (solid,) * n + (dark,) * (4 - n)) for n in (3, 2, 1, 0)],
                                 daemon=True)
        drain.start()  # it drains a corner at a time as Cozmo eats
        if frames:
            play_animation(cli, frames)
        drain.join(5)
        light(slot, (dark,) * 4)
        factory = cli.connected_objects.get(slot, {}).get("factory_id")
        eaten.add(factory if factory else "slot%d-%d" % (slot, len(eaten)))
        EXPLORE["eaten"] = len(eaten)
        if not feast:
            meals(hours, bites, ate=1)
        cli.conn.send(p.ObjectConnect(factory_id=0, object_id=slot))  # let it go: its slot for the next cube
        time.sleep(1.0)

    def call_cubes():  # its cubes called now, cube 1 first (not the ones it ate) - no waiting for one to show up
        find_cubes(cli, 12.0, skip=eaten)
        for slot in sorted(cli.connected_objects, key=lambda n: cli.connected_objects[n].get("factory_id", 0)):
            if slot in ready:
                ready.remove(slot)
            ready.append(slot)

    def wheels(left, right, secs):  # in small steps, so an edge stops it at once
        cli.drive_wheels(left, right)
        end = time.time() + secs
        while time.time() < end and not edge.is_set() and not stop.is_set():
            time.sleep(0.05)
        cli.stop_all_motors()
        if edge.is_set():  # back away from it, straight - no blind turn
            time.sleep(0.3)
            cli.drive_wheels(-40, -40, duration=0.8)
            edge.clear()

    def turn_to(heading, secs=8.0):  # on the spot, to a heading, by its own sense of where it faces
        end = time.time() + secs
        while time.time() < end:
            off = (heading - cli.pose.rotation.angle_z.radians + math.pi) % (2 * math.pi) - math.pi
            if abs(off) < 0.06:
                break
            v = max(20.0, min(60.0, abs(off) * 60.0))
            cli.drive_wheels(-v if off > 0 else v, v if off > 0 else -v)
            time.sleep(0.05)
        cli.stop_all_motors()

    def go_home():  # back where it started; onto the charger (backing on) if it started there
        EXPLORE["state"] = "going home"
        edge.clear()
        x0, y0, a0 = start
        tx, ty = (x0 + 100 * math.cos(a0), y0 + 100 * math.sin(a0)) if docked else (x0, y0)
        end = time.time() + 60
        while time.time() < end and not edge.is_set():
            dx, dy = tx - cli.pose.position.x, ty - cli.pose.position.y
            far = math.hypot(dx, dy)
            if far < 25:
                break
            turn_to(math.atan2(dy, dx), 4.0)
            cli.drive_wheels(60, 60)
            t = time.time() + min(far, 300) / 60.0
            while time.time() < t and not edge.is_set():
                time.sleep(0.05)
            cli.stop_all_motors()
        turn_to(a0)
        if docked and not edge.is_set():
            cli.set_lift_height(pycozmo.MAX_LIFT_HEIGHT.mm)  # lift up, out of the charger's way
            cli.drive_wheels(-40, -40)
            t = time.time() + 4.0
            while time.time() < t and not (cli.robot_status & flag.IS_ON_CHARGER):
                time.sleep(0.05)
            cli.stop_all_motors()
            cli.set_lift_height(pycozmo.MIN_LIFT_HEIGHT.mm)
        EXPLORE["state"] = "home" if (not docked or cli.robot_status & flag.IS_ON_CHARGER) else "near home"

    for slot in list(cli.connected_objects):  # let go of the cubes it holds: every one free to show up
        cli.conn.send(p.ObjectConnect(factory_id=0, object_id=slot))
    time.sleep(1.0)
    handlers = [(pycozmo.event.EvtCliffDetectedChange, on_edge), (pycozmo.event.EvtRobotPickedUpChange, on_pickup),
                (p.ObjectAvailable, on_cube), (p.ObjectConnectionState, on_connected)]
    for kind, fn in handlers:
        cli.add_handler(kind, fn)
    picked = False
    try:
        if hungry():  # hungry, still on its charger; then straight forward off it, looking for food
            say("hungry")
        if docked:  # straight forward, off the charger
            wheels(60, 60, 1.5)
        if hungry():
            say("looking")
            call_cubes()
        end = time.time() + seconds
        while time.time() < end and not stop.is_set():
            if ready and hungry():
                feed(ready.pop(0))
                if feast and not hungry():  # every cube eaten: full
                    break
                continue
            if hungry():  # a meal: no wandering - where it is, it calls its cubes again
                call_cubes()
                time.sleep(1.0)
                continue
            move = random.choice(["look", "drive", "drive", "swivel", "rest"])
            if move == "look":
                cli.set_head_angle(random.uniform(-0.3, 0.7))
                time.sleep(random.uniform(0.6, 1.2))
            elif move == "drive":
                wheels(50, 50, random.uniform(0.4, 1.0))
            elif move == "swivel":  # a small swivel on the spot, either way
                v = random.choice([-35, 35])
                wheels(v, -v, random.uniform(0.2, 0.5))
            elif move == "search":  # the app's own looking-for-a-cube
                native("anim_gamesetup_01", random.choice(["anim_gamesetup_idle_01", "anim_gamesetup_idle_02"]))
            else:
                time.sleep(random.uniform(0.5, 1.5))
        if feast and hungry():  # time up, cubes not all found
            native("anim_energy_cubenotfound", "anim_energy_cubenotfound_01")
        picked = bool(cli.robot_status & flag.IS_PICKED_UP)
    finally:
        cli.stop_all_motors()
        for slot in list(cli.connected_objects):  # every cube let go, dark: free for the other Cozmo
            light(slot, (dark,) * 4)
            cli.conn.send(p.ObjectConnect(factory_id=0, object_id=slot))
        for kind, fn in handlers:
            cli.del_handler(kind, fn)
        here = stop.is_set() and not EXPLORE["home"]
        stop.clear()
        if not here and not picked:
            go_home()
        else:
            EXPLORE["state"] = "stopped"
        cli.set_head_angle(0.1)


CUBE_COLOURS = {"food": (0, 0, 255), "blue": (0, 0, 255), "red": (255, 0, 0), "green": (0, 255, 0), "white": (255, 255, 255),
                "yellow": (255, 180, 0), "purple": (150, 0, 255), "cyan": (0, 160, 255), "pink": (255, 0, 120)}


def find_cubes(cli, seconds=5.0, want=4, skip=()):
    """its cubes, connected: those it has, else the cubes calling out now (up to want, four slots: 0 - 3).
    A free cube calls out on its own, many times a second; a cube another Cozmo holds is quiet. Only the cubes
    heard now count (PyCozmo's own list keeps every cube ever heard, the other Cozmo's too). Its slots freed
    first (cubes it held from before its helper started), then every cube heard connected at once."""
    from pycozmo import protocol_encoder as p
    if cli.connected_objects:
        return list(cli.connected_objects)
    for slot in range(4):
        cli.conn.send(p.ObjectConnect(factory_id=0, object_id=slot))
    kinds = (p.ObjectType.Block_LIGHTCUBE1, p.ObjectType.Block_LIGHTCUBE2, p.ObjectType.Block_LIGHTCUBE3)
    heard, last = [], [0.0]

    def on_heard(c, pkt):
        if pkt.factory_id not in heard and pkt.factory_id not in skip and pkt.object_type in kinds:
            heard.append(pkt.factory_id)
            last[0] = time.time()
    cli.add_handler(p.ObjectAvailable, on_heard)
    try:
        end = time.time() + seconds
        while time.time() < end and len(heard) < want and not (heard and time.time() - last[0] > 1.0):  # none new for 1 s: done
            time.sleep(0.1)
    finally:
        cli.del_handler(p.ObjectAvailable, on_heard)
    free = [n for n in range(4) if n not in cli.connected_objects]
    for slot, factory in zip(free, heard[:want]):
        cli.conn.send(p.ObjectConnect(factory_id=factory, object_id=slot))
    t = time.time() + 3.0  # their answers, together
    while time.time() < t and len(cli.connected_objects) < min(len(heard), want):
        time.sleep(0.05)
    return list(cli.connected_objects)

def cubes(cli, pattern="food", colour="blue"):
    """every cube's four lights: off, one colour, blink (on and off) or spin (one corner going round)."""
    import pycozmo
    from pycozmo import protocol_encoder as p
    name = colour if pattern in ("blink", "spin") else pattern
    if pattern != "off" and name not in CUBE_COLOURS:
        return "COZMO_NO_PATTERN %s - off, blink, spin, %s" % (name, ", ".join(CUBE_COLOURS))
    on = 0 if pattern == "off" else pycozmo.lights.Color(rgb=CUBE_COLOURS[name]).to_int16()
    if pattern == "blink":
        light = p.LightState(on_color=on, off_color=0, on_frames=15, off_frames=15)
    else:
        light = p.LightState(on_color=on, off_color=on)
    states = (light, p.LightState(), p.LightState(), p.LightState()) if pattern == "spin" else (light,) * 4
    found = find_cubes(cli)
    if not found:
        return "COZMO_NO_CUBES battery %.2f V" % cli.battery_voltage
    for slot in found:
        cli.conn.send(p.CubeId(object_id=slot, rotation_period_frames=40 if pattern == "spin" else 0))
        cli.conn.send(p.CubeLights(states=states))
    return "COZMO_CUBES_OK %d cube%s, battery %.2f V" % (len(found), "" if len(found) == 1 else "s", cli.battery_voltage)


SPEAK_HEAD = 0.1  # radians: at least level while it speaks, so its mouth is seen
# Asleep like a Vector: its head down, its eyes shut; now and then (peek, seconds), while nothing else
# is going on, it peeks: the head eases up to level, one eye or both open mid-way up; at level the eyes
# look around (one side, the other, back), each look easing over look_s; the eye(s) shut mid-way back down.
NAP = {"down": -0.25, "level": 0.0, "quiet": 30.0, "speed": 1.2}
NAP.update({"peek": (20.0, 60.0), "peek_for": (1.5, 3.0), "open_s": 0.4, "head_s": 0.6, "accel": 3.0, "look_s": 0.35})
# a sleepy head move: gentle start and stop, the whole tilt taking head_s (Vector's peek tilt is 0.6 s)
NAP_HEAD = {"accel": NAP["accel"], "max_speed": NAP["speed"], "duration": NAP["head_s"]}
# quiet that long (sleep_after, seconds), it puts its own head down (sleep, radians) and goes to sleep
NAP.update({"sleep_after": 60.0, "sleep": -0.4})
ASLEEP = {"shut": False, "eyes": (0.1, 0.1), "at": None}  # shut: asleep, nothing else going on; eyes: how far each is open; at: where a peek looks
# put to sleep (sleep C [S]), it snores while asleep the way a sleeping Vector does: one snore (anims/C.wav, a clip's
# own sounds) as it drops off, then quiet for wait seconds, then a bout of bout snores gap seconds apart, quiet again...
# S: those, as JSON from the settings (10_robots.json cozmos.snore, brobot_sleep.snore_wait_seconds); volume: 1.0 is the
# clip as made. Quiet while a peek has its head up and eyes open; stopped by its next command (a look too).
SNORE = {"volume": 0.1, "wait": [60.0, 180.0], "bout": [5, 10], "gap": [1.5, 5.0]}  # a sleeping Vector's own bouts and gaps
ASLEEP.update({"snore": None, "snore_at": 0.0, "snore_left": 0, "snore_how": dict(SNORE)})


SOUND = {"pcm": None}  # the samples of what it is playing, so a second sound mixes in instead of waiting


def sound_samples(path):
    """a sound file's samples at the rate a Cozmo plays (pycozmo's own loading, kept as samples)."""
    import wave
    import numpy as np
    from pycozmo import audio
    with wave.open(path) as w:
        raw = np.frombuffer(w.readframes(w.getnframes()), dtype="<i2")
        mixed = raw.reshape(-1, w.getnchannels()).mean(axis=1)
        return audio._resample(mixed, w.getframerate()).astype(np.float32)


def mix_play(cli, pcm):
    """the sound added to what it is playing now, sample by sample (both heard at once); returns its seconds."""
    import numpy as np
    import pycozmo
    from pycozmo import audio
    per = round(audio.SAMPLE_RATE / pycozmo.robot.FRAME_RATE)  # samples a frame sends
    q = cli.anim_controller.queue
    with q.lock:
        left = sum(1 for x in q.audio_queue if x is not None)
    old = SOUND["pcm"]
    tail = old[len(old) - left * per:] if old is not None and left else np.zeros(0, np.float32)
    mix = np.zeros(max(len(tail), len(pcm)), np.float32)
    mix[:len(tail)] += tail
    mix[:len(pcm)] += pcm
    mix = np.clip(np.rint(mix), -32768, 32767)
    pkts = audio.encode_pcm(mix.astype(np.int16))
    with q.lock:
        gone = left - sum(1 for x in q.audio_queue if x is not None)  # sent while this was mixed
        q.audio_queue.clear()
        q.audio_queue.extend(pkts[max(0, gone):])
    SOUND["pcm"] = mix[max(0, gone) * per:]
    return len(pcm) / audio.SAMPLE_RATE


def hush(cli):
    """what it is playing stops now."""
    with cli.anim_controller.queue.lock:
        cli.anim_controller.queue.audio_queue.clear()
    SOUND["pcm"] = None


def head_up(cli):
    """The head raised to at least level, when it is lower."""
    angle = getattr(cli, "head_angle", None)
    if angle is None or getattr(angle, "radians", -1.0) < SPEAK_HEAD - 0.03:
        cli.set_head_angle(SPEAK_HEAD)
        time.sleep(0.4)


def do(cli, what, arg=()):
    import pycozmo
    if what in ("play", "mouth", "wake"):
        head_up(cli)
    if what == "wake":  # awake: head up, eyes open (its snoring stopped with the command)
        return "COZMO_WAKE_OK battery %.2f V" % cli.battery_voltage
    if what == "play":
        cli.set_volume(VOLUME)
        speech = mouth_frames(*arg)
        SPEECH.extend(speech)  # with the sound: each frame sends one slice of it and one picture
        seconds = mix_play(cli, sound_samples(arg[0]) * loudness())
        try:  # its own length: a longer sound it was mixed into goes on after it
            end = time.time() + seconds
            time.sleep(0.3)  # the first frame out
            while time.time() < end and cli.anim_controller.playing_audio:
                time.sleep(0.05)
        finally:
            SPEECH.clear()
    elif what == "mouth":  # the eight shapes, to look at
        letters = [m for m in (arg[0].upper() if arg else "RMFAEOLT") if m in SHAPES]
        SPEECH.extend((m, 1.0) for m in letters for _ in range(45))
        time.sleep(1.5 * len(letters) + 0.2)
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
    elif what == "swivel":  # turn on the spot: the left track's mm/s (the right one's is its opposite), for so many seconds
        speed, hold = float(arg[0]), float(arg[1])
        cli.drive_wheels(speed, -speed, duration=hold)
    elif what == "explore":  # runs on its own; explore_stop ends it early
        if EXPLORE["thread"] is not None and EXPLORE["thread"].is_alive():
            return "COZMO_EXPLORE_OK already exploring, battery %.2f V" % cli.battery_voltage
        feast = int(arg[3]) if len(arg) > 3 else 0
        EXPLORE["thread"] = threading.Thread(target=explore, args=(cli, float(arg[0]) if arg else 60.0, *arg[1:3], feast) if len(arg) >= 3 else (cli, float(arg[0]) if arg else 60.0), daemon=True)
        EXPLORE["thread"].start()
        if feast:
            return "COZMO_EXPLORE_OK hungry for %d cubes, battery %.2f V" % (feast, cli.battery_voltage)
        return "COZMO_EXPLORE_OK meals %s, battery %.2f V" % (meals_line(*arg[1:3]), cli.battery_voltage)
    elif what == "explore_status":  # still exploring or done, and the cubes it ate
        going = EXPLORE["thread"] is not None and EXPLORE["thread"].is_alive()
        return "COZMO_EXPLORE_STATUS_OK %s, ate %d cube%s" % (EXPLORE["state"] if going else "done, " + (EXPLORE["state"] or "stopped"),
                                                             EXPLORE["eaten"], "" if EXPLORE["eaten"] == 1 else "s")
    elif what == "home":  # ends the explore: it goes back where it started, onto the charger
        if EXPLORE["thread"] is None or not EXPLORE["thread"].is_alive():
            return "COZMO_HOME_OK not exploring, battery %.2f V" % cli.battery_voltage
        EXPLORE["home"] = True
        EXPLORE["stop"].set()
        EXPLORE["thread"].join(90)
        return "COZMO_HOME_OK %s, battery %.2f V" % (EXPLORE["state"], cli.battery_voltage)
    elif what == "explore_stop":
        EXPLORE["stop"].set()
        if EXPLORE["thread"] is not None:
            EXPLORE["thread"].join(5)
    elif what == "sleep":  # to sleep now: its head down, its eyes shut (the nap's own sleep, not waiting for the quiet); sleep C: snoring
        cli.set_head_angle(NAP["sleep"], **NAP_HEAD)
        snore = os.path.join(os.path.dirname(os.path.abspath(__file__)), "anims", arg[0] + ".wav") if arg else ""
        how = dict(SNORE)
        if len(arg) > 1:
            import json
            how.update({k: v for k, v in json.loads(arg[1]).items() if k in SNORE})
        ASLEEP.update({"snore": snore if os.path.exists(snore) else None, "snore_at": time.time() + NAP["head_s"],
                       "snore_left": 1, "snore_how": how})  # the one as it drops off
        return "COZMO_SLEEP_OK battery %.2f V" % cli.battery_voltage
    elif what == "cubes":
        return cubes(cli, *(arg[:2] or ["food"]))
    elif what == "heard":  # heard S: every cube calling out for S seconds - its factory id, its strongest signal
        from pycozmo import protocol_encoder as p
        heard, kinds = {}, {}

        def on_cube(c, pkt):
            heard[pkt.factory_id] = max(heard.get(pkt.factory_id, -999), pkt.rssi)
            kinds[pkt.factory_id] = getattr(pkt.object_type, "name", str(pkt.object_type))
        cli.add_handler(p.ObjectAvailable, on_cube)
        try:
            time.sleep(float(arg[0]) if arg else 20.0)
        finally:
            cli.del_handler(p.ObjectAvailable, on_cube)
        held = [o.get("factory_id") for o in cli.connected_objects.values()]
        return "COZMO_HEARD_OK %d calling out%s; holds %d, battery %.2f V" % (
            len(heard), "".join(" %x %s (signal %d)" % (f, kinds.get(f, "?"), r) for f, r in sorted(heard.items())), len(held), cli.battery_voltage)
    elif what == "snap":  # one camera picture (fixed exposure, its head level - looking ahead): snap.jpg here
        cli.set_head_angle(SEE["head_far"])
        camera(cli)
        try:
            time.sleep(1.0)
            picture = newest_picture(time.time(), 4.0)
        finally:
            camera(cli, False)
        if picture is None:
            return "COZMO_SNAP_OK no picture from the camera"
        picture.save(os.path.join(os.path.dirname(os.path.abspath(__file__)), "snap.jpg"))
    elif what == "seecube":
        return see_cube(cli)
    elif what == "docklook":  # no wheels: its head down a little, is the charger's icon in sight (dock.jpg here)
        import numpy as np
        cli.set_head_angle(DOCK["head"])
        camera(cli, fixed=False)
        try:
            time.sleep(1.0)
            found, picture = dock_look(cli), newest_picture(time.time(), 2.0)
        finally:
            camera(cli, False)
        if picture is not None:
            picture.save(os.path.join(os.path.dirname(os.path.abspath(__file__)), "dock.jpg"))
        if found is None:
            return "COZMO_DOCKLOOK_OK no charger icon in sight, battery %.2f V" % cli.battery_voltage
        return "COZMO_DOCKLOOK_OK icon %s of the middle, %.0f%% of the picture wide (about %.0f mm away), %s, battery %.2f V" % (
            "%.0f%% %s" % (abs(found[0]) * 100, "left" if found[0] < 0 else "right"), found[1] * 100,
            DOCK["icon_mm"] / max(0.02, found[1] * DOCK["fov"]),
            ("the ramp's stripe %s" % ("straight: square on" if abs(found[4]) <= DOCK["lean"] else "leaning: it's %s of the charger's middle line" % ("left" if found[4] > 0 else "right"))) if found[4] is not None else
            "no stripe seen, " + ("square on" if abs(found[2]) <= DOCK["square"] else "seen slanted, its %s side nearer" % ("left" if found[2] > 0 else "right")),
            cli.battery_voltage)
    elif what == "dock":  # placed in front of its charger: it lines up, backs on, and goes to sleep; dock aim: no steps aside
        return dock(cli, aim=bool(arg) and arg[0] == "aim")
    elif what == "dockstep":  # one look and its move (dockstep N: N of them), no backing on - what it saw and did
        return dock(cli, int(arg[0]) if arg else 1)
    elif what == "cube":  # cube N on|off: its cube N (by factory id, 1 first) solid cyan, or dark; cube count - how many
        from pycozmo import protocol_encoder as p
        found = sorted(find_cubes(cli, 12.0), key=lambda n: cli.connected_objects[n].get("factory_id", 0))
        if arg and arg[0] == "count":
            return "COZMO_CUBE_OK %d cube%s, battery %.2f V" % (len(found), "" if len(found) == 1 else "s", cli.battery_voltage)
        n = int(arg[0]) - 1 if arg and arg[0].isdigit() else -1
        if not 0 <= n < len(found):
            return "COZMO_NO_CUBE %s - it has %d" % (arg[0] if arg else "", len(found))
        cyan = pycozmo.lights.Color(rgb=CUBE_COLOURS["cyan"]).to_int16() if arg[1:2] != ["off"] else 0
        cli.conn.send(p.CubeId(object_id=found[n]))
        cli.conn.send(p.CubeLights(states=(p.LightState(on_color=cyan, off_color=cyan),) * 4))
    elif what in ("anim", "anim_ready"):
        timing = [int(a) for a in arg[2:5] if re.fullmatch(r"-?\d+", a)] if len(arg) >= 4 and arg[2].isdigit() and arg[3].isdigit() else []
        sound = arg[2 + len(timing):]
        frames = animation(*arg[:2], *timing)
        if frames is None:
            return "COZMO_NO_ANIM " + arg[0]
        if what == "anim":
            track = os.path.join(os.path.dirname(os.path.abspath(__file__)), "anims", arg[1] + ".wav")
            if os.path.exists(track):  # the clip's own sounds (cozmo_clip_sound.py), mixed with any playing
                cli.set_volume(VOLUME)
                mix_play(cli, sound_samples(track) * loudness())
            if sound:  # a sound sent with it (anim <file> <clip> [cut length] -, on stdin): starts with the clip, both heard
                cli.set_volume(VOLUME)
                mix_play(cli, sound_samples(sound[0]) * loudness())
            play_animation(cli, frames)
    else:
        raise ValueError("no such move: " + what)
    return "COZMO_%s_OK battery %.2f V" % (what.upper(), cli.battery_voltage)


# The face, at the Cozmo's screen size (128 x 32, each line shown double height): two white square
# eyes with stepped corners, a dark ring inside each, a dark pupil with two shines - and, only while
# it speaks, a mouth under them. A look changes the eye's size (w, h), its lids - the lines each covers at the outer and
# inner end (up, low) - a smile's cheek, where the pupil rests (look) and how far it wanders (glance),
# its pace (hold: frames between glances; blink: one glance in N; shut: frames the eyes stay shut),
# and how its mouth sits while it speaks: width at rest, curve (+ smile, - frown), tilt.
EYE = {"w": 40, "h": 20, "up": (0, 0), "low": (0, 0), "cheek": 0, "look": (0, 0), "dy": 0,
       "glance": (5, 1), "hold": (15, 75), "blink": 3, "shut": 2, "mouth": (24, 0, 0)}
LOOKS = {  # one eye's changes, or (left, right); the mouth is the left's
    "neutral": {},
    "happy": {"w": 43, "cheek": 7, "look": (0, -2), "glance": (2, 0), "mouth": (32, 5, 0)},
    "excitement": {"w": 44, "h": 22, "glance": (3, 1), "hold": (8, 40), "mouth": (32, 5, 0)},
    "looking": {"glance": (6, 2), "hold": (20, 40), "mouth": (18, 0, 0)},
    "blink": {"glance": (0, 0), "hold": (10, 20), "blink": 1},
    "squint": {"up": (5, 5), "low": (4, 4), "glance": (4, 0), "mouth": (20, 0, 0)},
    "sleepy": {"up": (11, 10), "h": 18, "dy": 1, "look": (0, 3), "glance": (2, 0), "hold": (60, 120), "blink": 1, "shut": 24, "mouth": (12, 0, 0)},
    "bored": {"up": (8, 8), "look": (5, 2), "glance": (2, 0), "hold": (45, 120), "mouth": (24, -2, 0)},
    "skeptical": ({"up": (2, 2), "look": (4, 0), "glance": (2, 0), "mouth": (24, 0, -4)}, {"up": (9, 9), "low": (2, 2), "look": (4, 1), "glance": (2, 0)}),
    "annoyed": {"up": (4, 11), "low": (2, 2), "look": (0, 1), "glance": (2, 0), "mouth": (24, -3, 0)},
    "confused": ({"w": 41, "h": 22, "look": (2, -1), "glance": (2, 1), "mouth": (16, 2, 4)}, {"w": 35, "h": 15, "dy": 2, "look": (-2, 1), "glance": (2, 1)}),
    "sad": {"up": (10, 2), "h": 18, "dy": 1, "look": (0, 2), "glance": (2, 0), "hold": (45, 100), "mouth": (26, -5, 0)},
    "alert": {"w": 42, "h": 22, "glance": (6, 1), "hold": (3, 12), "blink": 8, "mouth": (12, 0, 0)},
}
LOOK_WORDS = {"idle": "neutral", "amazement": "excitement", "half-blink": "squint", "tired": "sleepy", "side-eye": "skeptical",
              "focused": "annoyed", "scanning": "alert"}
# The mouth's shapes, one per group of sounds (the Vectors' eight), drawn from line 22 down; R, rest, is the look's own line.
SHAPES = {
    "R": (),
    "M": ("", "", "", "", "  ############  ", " ############## ", "  ############  "),  # m b p
    "F": ("", "", " ################ ", "## ### #### ### ##", "## ### #### ### ##", "## ### #### ### ##", " ################ ", "  ##############  ", "    ##########    "),  # f v: teeth on the lower lip
    "A": ("      ################      ", "   ####              ####   ", " ###                    ### ", "##                        ##", "##                        ##", "##                        ##", "##                        ##", " ###                    ### ", "   ####              ####   ", "      ################      "),
    "E": ("", "", " ################################ ", "##  ### ### ### ## ### ### ###  ##", "##  ### ### ### ## ### ### ###  ##", "##                              ##", "##                              ##", " ################################ "),
    "O": ("   ########   ", " ####    #### ", "###        ###", "##          ##", "##          ##", "##          ##", "##          ##", "###        ###", " ####    #### ", "   ########   "),  # oh oo w r sh
    "L": ("      ################      ", "   ####     ####     ####   ", " ###       ######       ### ", "##         ######         ##", "##        ########        ##", "##        ########        ##", "##        ########        ##", " ###     ##########     ### ", "   ####  ##########  ####   ", "      ################      "),  # the tongue's tip up
    "T": ("     ##################     ", "  ###  ## ### ## ### ##  ### ", " ##    ## ### ## ### ##    ##", " ##                        ##", " ##      ############      ##", "  ###   ##############   ### ", "    ##  ##############  ##  ", "        ##############      ", "         ############       ", "           ########         "),  # th: the tongue out
}
SEEN_FIRST = "LTFMOAER"  # two shapes in one picture's time: the quick ones aren't missed
SPEECH = collections.deque()  # the voice playing now: (shape, how loud 0 - 1), frame by frame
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


def mouth_frames(wav, letters=""):
    """a voice file's mouth, (shape, how loud) for each frame sent to the Cozmo: the shapes its maker gave
    (letters, evenly spaced through it); none given, open when it's loud, closed in the pauses."""
    loud = []
    with wave.open(wav) as w:
        size = 744 * w.getframerate() // 22050  # one frame's sound
        while True:
            part = array.array("h", w.readframes(size))[::8]
            if not part:
                break
            loud.append((sum(v * v for v in part) / len(part)) ** 0.5)
    top = max(sorted(loud)[len(loud) * 9 // 10], 1) if loud else 1
    letters = "".join(m for m in letters.upper() if m in SHAPES)
    frames = []
    for i in range(0, len(loud), 2):  # two frames each: a mouth, not a flicker
        here = loud[i:i + 2]
        part = min(1.0, sum(here) / len(here) / top)
        now = letters[i * len(letters) // len(loud):max((i + 2) * len(letters) // len(loud), i * len(letters) // len(loud) + 1)]
        shape = min(now, key=SEEN_FIRST.index) if now else "R" if part < 0.12 else "A"
        frames += [(shape, part)] * len(here)
    return frames


def draw_mouth(d, mouth, cx, speech):
    """speech: the voice's (shape, how loud) now; None when nothing plays - no mouth."""
    if speech is None:
        return
    shape, loud = speech
    rows, (wide, curve, tilt) = SHAPES[shape], mouth
    if not rows:
        for i in range(wide):
            t = i / (wide - 1)
            y = round(27 + curve * (0.5 - (2 * t - 1) ** 2) + tilt * (t - 0.5))
            d.line((cx - wide // 2 + i, y, cx - wide // 2 + i, y + 1), fill=1)
        return
    top = 22
    if shape in "AO" and loud < 0.6:  # quieter: not as far open
        less = 1 if loud > 0.35 else 2
        rows, top = rows[:5 - less] + rows[5 + less:], top + less
    for y, row in enumerate(rows, top):
        for i, dot in enumerate(row):
            if dot == "#":
                d.point((cx - len(row) // 2 + i, y), fill=1)


def face_picture(name="neutral", at=(0.0, 0.0), drift=0, open_=1.0, speech=None):
    """at: where in its glance the pupil is, -1 to 1 across and down."""
    from PIL import Image, ImageDraw
    im = Image.new("1", (128, 32), 0)
    d = ImageDraw.Draw(im)

    def stepped(x1, y1, x2, y2, fill):  # a box with two steps at each corner
        for i, j in ((2, 0), (1, 1), (0, 2)):
            if y2 - j >= y1 + j:
                d.rectangle((x1 + i * 2, y1 + j, x2 - i * 2, y2 - j), fill=fill)

    for side, e in enumerate(look_eyes(name)):
        o = open_[side] if isinstance(open_, tuple) else open_  # one eye open, the other shut
        w, h = e["w"], max(2, round(e["h"] * o))
        cx, cy = (38, 90)[side] + drift, 11 + e["dy"]
        x1, y1 = cx - w // 2, cy - h // 2
        x2, y2 = x1 + w - 1, y1 + h - 1
        if h < 9:  # nearly shut: a bar, where the lids meet
            down = (sum(e["up"]) - sum(e["low"])) // 4
            y1, y2 = y1 + down, y2 + down
            d.rectangle((x1, y1, x2, y2), fill=1)
            continue
        stepped(x1, y1, x2, y2, 1)
        stepped(x1 + 3, y1 + 2, x2 - 3, y2 - 2, 0)
        stepped(x1 + 6, y1 + 3, x2 - 6, y2 - 3, 1)
        if h < 13:
            continue
        pw, ph = (18, 10) if h >= 18 else (15, 7)
        px = cx - pw // 2 + e["look"][0] + round(at[0] * e["glance"][0])
        py = cy - ph // 2 + e["look"][1] + round(at[1] * e["glance"][1])
        stepped(px, py, px + pw - 1, py + ph - 1, 0)
        d.rectangle((px + 3, py + 2, px + 7, py + 3), fill=1)
        d.rectangle((px + pw - 6, py + ph - 3, px + pw - 5, py + ph - 3), fill=1)
        if o < 1:  # on its way shut: no lids of its own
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
    draw_mouth(d, look_eyes(name)[0]["mouth"], 64 + drift, speech)
    return im


# how far an eye opens or shuts in one frame, at most (1.0 = all the way): a blink, and the slower
# falling asleep, waking and sleepy peeks
EYE_EASE = {"blink": 0.3, "sleepy": 0.08}
FACE_RESEND = 10  # frames: an unchanged face is sent again after this many (a third of a second)


def eyes():
    """what the eyes do, frame by frame: glance, pause, sometimes blink - in the look now."""
    import random
    at, drift = (0.0, 0.0), 0
    while True:
        name = look_now()
        e = look_eyes(name)[0]
        to, to_drift = (random.uniform(-1, 1), random.uniform(-1, 1)), random.randint(-EYE_DRIFT, EYE_DRIFT)
        for i in range(1, EYE_STEPS + 1):
            part = i / EYE_STEPS
            yield name, tuple(a + (b - a) * part for a, b in zip(at, to)), round(drift + (to_drift - drift) * part), 1.0
        at, drift = to, to_drift
        for _ in range(random.randint(*e["hold"])):
            if look_now() != name:
                break
            yield name, at, drift, 1.0
        if look_now() == name and random.randrange(e["blink"]) == 0:
            half = [] if any(e["up"]) else [0.6]  # lids already part shut close straight down
            for open_ in (*half, *[0.1] * e["shut"], *half, 1.0):
                yield name, at, drift, open_


SHOW = {"text": "", "until": 0.0}  # a Bingo ball's letter or number on the face, until then


def show(arg):
    """show <text> [seconds]: the text in a ball on the face (a Bingo ball's letter or number), then
    the eyes again; "show off" ends it now."""
    if not arg or arg[0] == "off":
        SHOW["until"] = 0.0
        return "COZMO_OK show off"
    seconds = float(arg[1]) if len(arg) > 1 else 12.0
    SHOW["text"], SHOW["until"] = arg[0][:3], time.time() + seconds
    return "COZMO_OK show %s %.0f s" % (SHOW["text"], seconds)


def show_picture(text):
    """the text in a ball, as big as the face allows."""
    from PIL import Image, ImageDraw, ImageFont
    im = Image.new("1", (128, 32), 0)
    d = ImageDraw.Draw(im)
    d.ellipse((64 - 26, 0, 64 + 26, 31), outline=1, width=2)
    size = 26 if len(text) == 1 else 22 if len(text) == 2 else 16
    try:
        font = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf", size)
    except OSError:
        font = ImageFont.load_default()
    x1, y1, x2, y2 = d.textbbox((0, 0), text, font=font)
    d.text((64 - (x2 - x1) // 2 - x1, 16 - (y2 - y1) // 2 - y1), text, font=font, fill=1)
    return im


def face():
    """one picture per frame sent, or None to keep the last one: the eyes, and the mouth with the voice;
    a ball shown (show) in their place while it lasts."""
    import random
    shown, lids, sleepy, since = None, (1.0, 1.0), False, 0

    def fresh(now):  # unchanged pictures are sent again now and then: an animation's end blanks the screen
        nonlocal since
        since = 0 if now != shown or since >= FACE_RESEND else since + 1
        return since == 0

    def eased(want, step):  # each eye moves toward how open it should be by step a frame at most: no snaps
        want = want if isinstance(want, tuple) else (want, want)
        return tuple(round(c + max(-step, min(step, w - c)), 3) for c, w in zip(lids, want))

    for now in eyes():
        if SHOW.pop("redraw", False):  # a clip drew over the face
            shown = None
        try:
            now += (SPEECH.popleft(),)
        except IndexError:
            now += (None,)
        if time.time() < SHOW["until"]:
            now = ("show", SHOW["text"])
            yield show_picture(SHOW["text"]) if fresh(now) else None
            shown = now
            continue
        asleep = ASLEEP["shut"] and now[4] is None
        if asleep:  # asleep: the eyes where they were, shut or peeking
            now = (now[0], ASLEEP["at"] or now[1], now[2], ASLEEP["eyes"], None)
        before = lids
        lids = eased(now[3], EYE_EASE["sleepy" if asleep or sleepy else "blink"])
        sleepy = asleep or (sleepy and lids != before)  # waking: slow until the eyes are open
        now = now[:3] + (lids, now[4])
        yield face_picture(*now) if fresh(now) else None
        shown = now


def connect():
    import pycozmo
    cli = pycozmo.Client(enable_procedural_face=True)  # a Cozmo only shows what it is sent
    cli.anim_controller.face_generator = face()
    try:
        cli.start()
        cli.connect()
        cli.wait_for_robot(timeout=15)  # the robot finishes starting up first, so the first move is not dropped
    except BaseException:
        try:  # a failed try stops its own workers, so retries never pile them up
            cli.disconnect()
        except Exception:  # noqa: BLE001
            pass
        try:
            cli.stop()
        except Exception:  # noqa: BLE001
            pass
        raise
    time.sleep(0.5)
    return cli


def charger(cli):
    from pycozmo.robot import RobotStatusFlag as flag
    return (", on the charger" if cli.robot_status & flag.IS_ON_CHARGER else "") + (", charging" if cli.robot_status & flag.IS_CHARGING else "")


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
    state = {"cli": None, "err": "starting", "last": time.time()}  # last: the last command's time
    lock = threading.Lock()

    def keep():  # connect, and reconnect when the Cozmo drops off
        while True:
            with lock:
                cli = state["cli"]
                released = os.path.exists(RELEASED)
                alive = cli is not None and time.time() - getattr(cli, "_gopod_seen", 0) < 20
                if cli is not None and (released or not alive):
                    why = "released" if released else "dropped - no word from the Cozmo for 20 s"
                    print(time.strftime("%H:%M:%S") + " COZMO_KEEP " + why, flush=True)
                    try:
                        cli.disconnect()
                        cli.stop()
                    except Exception:  # noqa: BLE001
                        pass
                    state["cli"] = None
                if released:
                    state["err"] = "released"
                elif state["cli"] is None:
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
            look_again.wait(5)
            look_again.clear()

    def nap():  # head down, quiet: now and then up to level, one eye or both peek, shut, back down
        def ease(to):  # the eyes open (or shut) a little each frame over NAP["open_s"], not all at once
            start, steps = ASLEEP["eyes"], 10
            for i in range(1, steps + 1):
                ASLEEP["eyes"] = tuple(f + (t - f) * i / steps for f, t in zip(start, to))
                time.sleep(NAP["open_s"] / steps)

        def look(to):  # the eyes move to look somewhere a little each frame over NAP["look_s"]
            start, steps = ASLEEP["at"] or (0.0, 0.0), 10
            for i in range(1, steps + 1):
                ASLEEP["at"] = tuple(f + (t - f) * i / steps for f, t in zip(start, to))
                time.sleep(NAP["look_s"] / steps)

        import random
        nxt = time.time() + random.uniform(*NAP["peek"])
        while True:
            time.sleep(2)
            with lock:
                cli = state["cli"]
                down = getattr(getattr(cli, "head_angle", None), "radians", 1.0) if cli is not None else 1.0
                if cli is not None and down > NAP["down"] and not busy(cli) and time.time() - state["last"] > NAP["sleep_after"]:
                    cli.set_head_angle(NAP["sleep"], **NAP_HEAD)  # quiet a while: head down, to sleep
                    down = NAP["sleep"]
                ASLEEP["shut"] = cli is not None and down <= NAP["down"] and not busy(cli)
                if ASLEEP["shut"] and ASLEEP["snore"] and time.time() >= ASLEEP["snore_at"]:  # asleep: the next snore
                    how = ASLEEP["snore_how"]
                    if ASLEEP["snore_left"] > 0:  # in a bout: one snore, then the gap
                        cli.set_volume(VOLUME)
                        secs = mix_play(cli, sound_samples(ASLEEP["snore"]) * float(how["volume"]))
                        ASLEEP["snore_left"] -= 1
                        ASLEEP["snore_at"] = time.time() + secs + (random.uniform(*how["gap"]) if ASLEEP["snore_left"] else 0)
                    else:  # the bout done: quiet a while, then the next bout
                        ASLEEP["snore_left"] = random.randint(*[int(b) for b in how["bout"]])
                        ASLEEP["snore_at"] = time.time() + random.uniform(*how["wait"])
            if time.time() < nxt:
                continue
            nxt = time.time() + random.uniform(*NAP["peek"])
            with lock:
                cli = state["cli"]
                if cli is None or busy(cli):
                    continue
                down = getattr(getattr(cli, "head_angle", None), "radians", 1.0)
                if down > NAP["down"]:
                    continue
            eyes = random.choice(((1.0, 0.1), (0.1, 1.0), (1.0, 1.0)))  # one eye, the other, or both
            mid = max(0.0, (NAP["head_s"] - NAP["open_s"]) / 2)  # the eyes' change centred on the head's tilt
            with lock:
                cli = state["cli"]
                if cli is None or busy(cli):
                    continue
                resume = ASLEEP["snore_at"]
                if ASLEEP["snore"]:  # no snoring with its head up and eyes open
                    hush(cli)
                    ASLEEP["snore_at"] = float("inf")
                cli.set_head_angle(NAP["level"], **NAP_HEAD)
                up_at = time.time()
            time.sleep(mid)  # the eye(s) open mid-way up the tilt
            ease(eyes)
            side, hold = random.choice((-1.0, 1.0)), random.uniform(*NAP["peek_for"]) / 3
            for to in ((side, 0.0), (-side, 0.0), (0.0, 0.0)):  # at level: a look around
                look(to)
                time.sleep(hold)
            with lock:
                cli = state["cli"]
                if cli is not None and state["last"] < up_at and not busy(cli):  # nobody moved it meanwhile
                    cli.set_head_angle(down, **NAP_HEAD)  # back down to sleep
            time.sleep(mid)  # the eye(s) close mid-way down the tilt
            ease((0.1, 0.1))
            ASLEEP["at"] = None
            ASLEEP["snore_at"] = max(resume, time.time() + NAP["head_s"])  # eyes shut, head down: its snoring goes on where it was

    def busy(cli):  # a command lately, exploring, or speaking
        going = EXPLORE["thread"] is not None and EXPLORE["thread"].is_alive() or DOCK["going"]
        return going or bool(SPEECH) or time.time() - state["last"] < NAP["quiet"]

    look_again = threading.Event()
    threading.Thread(target=keep, daemon=True).start()
    threading.Thread(target=nap, daemon=True).start()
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
            if what in ("release", "back"):
                look_again.set()
                conn.sendall(b"COZMO_OK\n")
                continue
            with lock:
                cli = state["cli"]
                if what not in ("status", "look"):
                    state["last"] = time.time() - (NAP["sleep_after"] + 1 if what == "sleep" else 0)  # sleep: quiet already
                if what != "status" and ASLEEP["snore"] and cli is not None:  # woken (a look too): the snoring stops now
                    ASLEEP["snore"] = None
                    hush(cli)
                if what == "look":
                    reply = set_look(arg)
                elif what == "show":
                    reply = show(arg)
                elif cli is None:
                    reply = "COZMO_DOWN " + state["err"]
                elif what == "status":
                    reply = "COZMO_UP battery %.2f V%s" % (cli.battery_voltage, charger(cli))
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
    if what == "meals":
        print("COZMO_MEALS_OK " + meals_line(*sys.argv[2:4]))
        return
    if what == "release":
        open(RELEASED, "w").close()
    elif what == "back" and os.path.exists(RELEASED):
        os.unlink(RELEASED)
    elif os.path.exists(RELEASED) and what != "status":
        print("COZMO_DOWN released")
        sys.exit(1)
    wav = None
    arg = sys.argv[2:]
    if what == "play" or (what == "anim" and len(arg) > 2 and arg[-1] == "-"):  # the sound on stdin
        fd, wav = tempfile.mkstemp(suffix=".wav", prefix="gopod_cozmo_")
        with os.fdopen(fd, "wb") as f:
            f.write(sys.stdin.buffer.read())
        arg = [wav] + arg[:1] if what == "play" else arg[:-1] + [wav]
    try:
        try:
            reply = ask(" ".join([what] + arg))
        except (FileNotFoundError, ConnectionRefusedError):
            if what in ("status", "look", "release", "back"):
                print("COZMO_NO_HELPER")
                sys.exit(2)
            import pycozmo
            with pycozmo.connect(enable_procedural_face=True, log_level="WARNING") as cli:
                cli.anim_controller.face_generator = face()
                cli.wait_for_robot()
                time.sleep(0.5)
                reply = do(cli, what, arg)
        print(reply)
        sys.exit(1 if reply.startswith(("COZMO_DOWN", "COZMO_NO_")) else 0)
    finally:
        if wav:
            os.unlink(wav)


if __name__ == "__main__":
    main()
