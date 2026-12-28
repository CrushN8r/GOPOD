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
                                     anim_ready F C - made ready, not played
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
  python3 cozmo_keep.py meals [H B]  "COZMO_MEALS_OK 1 of 3 today, hungry, 2 bites of 3" (meals.json here)
  python3 cozmo_keep.py cubes P [C]  its cubes' lights: off, food (solid blue), a colour (CUBE_COLOURS),
                                     blink C or spin C (one corner going round); finds its cubes first
  python3 cozmo_keep.py look L [N]   its face's look (for N seconds, then neutral); looks - every look's name
  python3 cozmo_keep.py release      lets go of the Cozmo, for a phone's Cozmo app, until:
  python3 cozmo_keep.py back         connects to it again

play, nod and arm go through the helper when it's running, else connect on their own."""
import array
import collections
import os
import socket
import sys
import tempfile
import threading
import time
import wave

SOCK = os.path.join(tempfile.gettempdir(), "gopod_cozmo_keep.sock")
RELEASED = os.path.join(os.path.dirname(os.path.abspath(__file__)), "released")  # this file here: the Cozmo is let go
VOLUME = 65535  # 0..65535, loudest

# The Vectors' test moves (run_robot_control_song_001.py), same speeds and holds.
NOD_SPEED, NOD_LEAD_IN_SPEED, NOD_LEG = 3, 2, 0.36
NOD = [(0, 0.3), (NOD_LEAD_IN_SPEED, 0.3), (0, 0.4), (-NOD_SPEED, NOD_LEG), (NOD_SPEED, NOD_LEG), (0, 0.5),
       (-NOD_SPEED, NOD_LEG), (NOD_SPEED, NOD_LEG), (0, 0.6)]
ARM_UP_MM = 55.0
ARM = [("rest", 0.3), ("up", 0.6), ("up", 1.2), ("rest", 0.8)]


FRAME = 1000 / 30  # a Cozmo's frame, ms
READY = {}  # animations made ready to play: (file, clip) -> its frames, each (picture or None, [moves])


def animation(name, clip):
    """a clip from anims/, frame by frame, as it is."""
    if (name, clip) not in READY:
        from pycozmo import anim, anim_encoder
        path = os.path.join(os.path.dirname(os.path.abspath(__file__)), "anims", os.path.basename(name) + ".bin")
        if not os.path.exists(path):
            return None
        found = next(c for c in anim_encoder.AnimClips.from_fb_file(path).clips if c.name == clip)
        moments = anim.PreprocessedClip.from_anim_clip(found).keyframes
        frames = [[None, []] for _ in range(round(max(moments) / FRAME) + 1)]
        for at in sorted(moments):
            frame = frames[round(at / FRAME)]
            for move in moments[at]:
                if type(move).__name__ == "DisplayImage":
                    frame[0] = move
                else:
                    frame[1].append(move)
        READY[(name, clip)] = frames
    return READY[(name, clip)]


def play_animation(cli, frames):
    """the frames on their own times (PyCozmo's player waits twice between them: half speed)."""
    from pycozmo import protocol_encoder as p
    show = cli.anim_controller
    cli.cancel_anim()
    show.play_anim_frame(None, None, (p.StartAnimation(anim_id=1),))
    for picture, moves in frames:
        show.play_anim_frame(None, picture, moves)
    show.play_anim_frame(None, None, (p.EndAnimation(),))
    time.sleep((len(frames) + 2) * FRAME / 1000)
    show.playing_animation = False  # its own eyes again, even if the Cozmo never said it was done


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


def camera(cli, on=True):
    """its camera (black and white unless SEE colour): the newest picture kept in CAMERA."""
    import pycozmo

    def picture(c, image):
        CAMERA["picture"], CAMERA["at"] = image, time.time()
    if on:
        CAMERA["picture"] = None
        cli.add_handler(pycozmo.event.EvtNewRawCameraImage, picture)
        CAMERA["handler"] = picture
        cli.enable_camera(enable=True, color=SEE["colour"])  # black and white: PyCozmo puts colour pictures together wrong
        from pycozmo import protocol_encoder as p  # fixed exposure and gain: a blink's two pictures alike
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
# Asleep like a Vector: while its head is tilted down and nothing else is going on, now and then the
# head comes up to level, stays a moment, and goes back down.
NAP = {"down": -0.25, "level": 0.0, "every": (45.0, 120.0), "hold": (3.0, 6.0), "quiet": 30.0, "speed": 1.2}
# asleep, its eyes are shut; now and then (peek, seconds) one eye, left or right, opens a moment (peek_for)
NAP.update({"peek": (20.0, 60.0), "peek_for": (1.5, 3.0)})
# quiet that long (sleep_after, seconds), it puts its own head down (sleep, radians) and goes to sleep
NAP.update({"sleep_after": 60.0, "sleep": -0.4})
ASLEEP = {"shut": False, "next": 0.0, "side": 0, "until": 0.0}  # shut: head down and nothing else going on


def head_up(cli):
    """The head raised to at least level, when it is lower."""
    angle = getattr(cli, "head_angle", None)
    if angle is None or getattr(angle, "radians", -1.0) < SPEAK_HEAD - 0.03:
        cli.set_head_angle(SPEAK_HEAD)
        time.sleep(0.4)


def do(cli, what, arg=()):
    import pycozmo
    if what in ("play", "mouth"):
        head_up(cli)
    if what == "play":
        cli.set_volume(VOLUME)
        sound, speech = pycozmo.audio.load_wav(arg[0]), mouth_frames(*arg)
        SPEECH.extend(speech)  # with the sound: each frame sends one slice of it and one picture
        cli.anim_controller.play_audio(sound)
        try:
            cli.wait_for(pycozmo.event.EvtAudioCompleted, timeout=120)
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
    elif what == "sleep":  # to sleep now: its head down, its eyes shut (the nap's own sleep, not waiting for the quiet)
        cli.set_head_angle(NAP["sleep"], max_speed=NAP["speed"])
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
        frames = animation(*arg)
        if frames is None:
            return "COZMO_NO_ANIM " + arg[0]
        if what == "anim":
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
    shown = None
    for now in eyes():
        try:
            now += (SPEECH.popleft(),)
        except IndexError:
            now += (None,)
        if time.time() < SHOW["until"]:
            now = ("show", SHOW["text"])
            yield show_picture(SHOW["text"]) if now != shown else None
        elif ASLEEP["shut"] and now[4] is None:  # asleep: the eyes shut, where they were; now and then one peeks
            t = time.time()
            if not ASLEEP["next"]:
                ASLEEP["next"] = t + random.uniform(*NAP["peek"])
            if t >= ASLEEP["next"]:
                ASLEEP["side"], ASLEEP["until"] = random.randrange(2), t + random.uniform(*NAP["peek_for"])
                ASLEEP["next"] = ASLEEP["until"] + random.uniform(*NAP["peek"])
            shut = [0.1, 0.1]
            if t < ASLEEP["until"]:
                shut[ASLEEP["side"]] = 1.0
            now = now[:3] + (tuple(shut), None)
            yield face_picture(*now) if now != shown else None
        else:
            yield face_picture(*now) if now != shown else None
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

    def nap():  # head down, quiet: now and then up to level, a moment, back down
        import random
        nxt = time.time() + random.uniform(*NAP["every"])
        while True:
            time.sleep(2)
            with lock:
                cli = state["cli"]
                down = getattr(getattr(cli, "head_angle", None), "radians", 1.0) if cli is not None else 1.0
                if cli is not None and down > NAP["down"] and not busy(cli) and time.time() - state["last"] > NAP["sleep_after"]:
                    cli.set_head_angle(NAP["sleep"], max_speed=NAP["speed"])  # quiet a while: head down, to sleep
                    down = NAP["sleep"]
                ASLEEP["shut"] = cli is not None and down <= NAP["down"] and not busy(cli)
            if time.time() < nxt:
                continue
            nxt = time.time() + random.uniform(*NAP["every"])
            with lock:
                cli = state["cli"]
                if cli is None or busy(cli):
                    continue
                down = getattr(getattr(cli, "head_angle", None), "radians", 1.0)
                if down > NAP["down"]:
                    continue
                ASLEEP["shut"] = False  # eyes open as the head comes up
                cli.set_head_angle(NAP["level"], max_speed=NAP["speed"])
                up_at = time.time()
            time.sleep(random.uniform(*NAP["hold"]) + 1.0)
            with lock:
                cli = state["cli"]
                if cli is not None and state["last"] < up_at and not busy(cli):  # nobody moved it meanwhile
                    cli.set_head_angle(down, max_speed=NAP["speed"])
                    ASLEEP["shut"] = True  # and shut again as it goes back down

    def busy(cli):  # a command lately, exploring, or speaking
        going = EXPLORE["thread"] is not None and EXPLORE["thread"].is_alive()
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
    if what == "play":
        fd, wav = tempfile.mkstemp(suffix=".wav", prefix="gopod_cozmo_")
        with os.fdopen(fd, "wb") as f:
            f.write(sys.stdin.buffer.read())
        arg = [wav] + arg[:1]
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
