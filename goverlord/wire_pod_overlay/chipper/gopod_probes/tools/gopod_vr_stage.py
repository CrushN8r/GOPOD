#!/usr/bin/env python3
"""GOPOD's virtual stage - an app on the VR/AR core (gopod_vr_core.py). Each Brobot is spotted by
his Lego body (Brobot 1 red, Brobot 2 blue, vr_markers), and the Vector cube on the stage, a must.
--go: each in turn, off his charger to his place, about a foot out from it (vr_stage.ahead_mm) - beside
the cube when it's there: he looks via the RunCam, nudges, looks again, until he's there.
--xpass: one Brobot across the stage to beside the cube, his side of it (vr_stage.sides): off his charger,
angled in to just before the cube's side, on to just past its corner, then backed into his spot beside it -
a top view and a picture from his own camera at each stop (--pics)."""
import argparse
import math
import os
import signal
import sys
import threading
import time
import urllib.request

import cv2
import numpy as np

import gopod_vr_core as core
import gopod_vr_air_hockey as hockey

CUBE_ICON_MM = (18.0, 32.0)  # the light square symbol on its top
CUBE_MM = (36.0, 58.0)  # the Vector cube as the camera sees it, its sides (44 mm, 1.75 in)
FUZZY_MM = 30.0         # this near his place: there
CUBE_R_MM = 44.0        # the cube may sit at any angle: kept clear as a circle this far round its middle (1.75 in)
BODY_MM = 100.0         # a Brobot, nose to tail
CLEAR_MM = 65.0         # beside the cube: his middle at least this far from its middle
STAGE_LOG = "~/.gopod_stage_last.log"  # each look and nudge, to read back after a run
MOVES = 2               # moves at most: each a turn toward his place, then one steered drive
STAY_LOOK_S = 1.0       # staying: a look at each this often
STRAIGHT_DEG = 15.0     # there: facing within this of his charger's way, no straightening
TURNED_DEG = 25.0       # facing his place within this: drive (the steering does the rest)
TURN_WHEELS = 60.0      # wheel speed turning where he stands
TURN_LOOK_S = 0.4       # turning: a look this often
DRIVE_WHEELS = 60.0     # wheel speed of the drive
TURN_PART = 30.0        # wheel speed a full steer adds and takes
STEER = 1.5             # steer per radian he's off


def find_cube(img, bar):
    """The Vector cube: a dark, square piece on the stage (its size CUBE_MM), the one nearest a cube's
    size; or None."""
    mm_px = core.BAR_MM / bar["w"]
    stage = core.stage_area(img, bar)
    grey = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)
    dark = cv2.inRange(grey, 0, int(0.65 * np.median(grey[stage])))
    dark[~stage] = 0
    best = None
    for c in cv2.findContours(dark, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)[0]:
        (px, py), (w, h), _ = cv2.minAreaRect(c)
        if CUBE_MM[0] <= min(w, h) * mm_px and max(w, h) * mm_px <= CUBE_MM[1] and cv2.contourArea(c) >= 0.6 * w * h:
            off = abs((w + h) / 2 * mm_px - sum(CUBE_MM) / 2)
            if best is None or off < best[0]:
                best = (off, core.to_mm(bar, px, py))
    if best:
        return best[1]
    # touching something dark (a Brobot), the cube's own outline is lost: its light square symbol on top,
    # CUBE_ICON_MM, nearly square and filled, in the dark
    cs, hier = cv2.findContours(dark, cv2.RETR_CCOMP, cv2.CHAIN_APPROX_SIMPLE)
    for i, c in enumerate(cs):
        if hier[0][i][3] < 0:
            continue
        (px, py), (w, h), _ = cv2.minAreaRect(c)
        a, b = sorted((w * mm_px, h * mm_px))
        if CUBE_ICON_MM[0] <= a and b <= CUBE_ICON_MM[1] and b / a < 1.25 and cv2.contourArea(c) >= 0.8 * w * h:
            return core.to_mm(bar, px, py)
    return None


class Camera:
    """The newest frame, read all the time in the background."""

    def __init__(self):
        self.cap, self.img, self.on = core.open_camera(), None, True
        self.img = core.one_frame(self.cap)
        threading.Thread(target=self.run, daemon=True).start()

    def run(self):
        while self.on:
            ok, img = self.cap.read()
            if ok:
                self.img = img

    def close(self):
        self.on = False
        time.sleep(0.2)
        self.cap.release()


def where(cam, bar, name, looks=8):
    """Where he is (mm) and his facing (radians, toward his yellow head), from the newest pictures -
    the first that shows both; his facing None when no picture shows his head, both None when none
    shows him."""
    for _ in range(looks):
        img = cam.img
        p = core.find_markers(img, bar).get(name)
        f = core.find_facing(img, bar, p) if p else None
        if f is not None:
            return p, f
        time.sleep(0.1)
    return p, None


class StageRobot(hockey.Robot):
    """A Brobot moved by what the RunCam sees: where he is, which way he faces and where the cube is - his
    place worked out from each look. Two moves at most. Nothing about his wheels is assumed: when to
    stop and which way a turn goes are seen."""

    sign = 1

    def sleep(self):
        """Wheels stopped, then asleep where he is (GOPOD's sleep intent) - he stays put."""
        self.wheels(0)
        self.send("/api-sdk/release_behavior_control", {})
        self.send("/api-sdk/cloud_intent", {"intent": "intent_system_sleep"})

    def snap(self, path):
        """One picture from his own camera (Wire-Pod's camera page), saved to path. False when none came."""
        try:
            feed = urllib.request.urlopen(self.base + "/cam-stream?serial=" + self.serial, timeout=5)
            buf, until = b"", time.time() + 5
            while time.time() < until:
                buf += feed.read(4096)
                a = buf.find(b"\xff\xd8")
                b = buf.find(b"\xff\xd9", a + 2) if a >= 0 else -1
                if b > 0:
                    open(path, "wb").write(buf[a:b + 2])
                    feed.close()
                    return True
            feed.close()
        except OSError:
            pass
        return False

    def straighten(self, cam, bar, want):
        """Turned where he stands to face want (radians, as he faced on his charger), when more than
        STRAIGHT_DEG off; looked at after each bit of turning."""
        log = open(os.path.expanduser(STAGE_LOG), "a")
        try:
            for _ in range(24):
                pos, facing = where(cam, bar, self.name, looks=3)
                if facing is None:
                    return
                err = (want - facing + math.pi) % (2 * math.pi) - math.pi
                log.write("%.1f  straighten: facing %.0f  off %.0f deg\n" % (time.time(), math.degrees(facing), math.degrees(err)))
                if abs(err) < math.radians(STRAIGHT_DEG):
                    return
                sgn = self.sign if err > 0 else -self.sign
                self.wheels(-sgn * TURN_WHEELS, sgn * TURN_WHEELS)
                time.sleep(min(TURN_LOOK_S, abs(err) / math.radians(60)))
                self.wheels(0)
                time.sleep(0.15)
                _, after = where(cam, bar, self.name, looks=3)
                if after is not None:
                    went = (after - facing + math.pi) % (2 * math.pi) - math.pi
                    if went * err < 0 and abs(went) > math.radians(8):
                        self.sign = -self.sign
        finally:
            self.wheels(0)
            log.close()

    def go(self, cam, bar, place_now, near=FUZZY_MM, back=False):
        """Onto place_now() (mm, asked afresh each look) in MOVES moves at most: each move turns him toward
        it where he stands, then one drive, steered by the RunCam as he rolls, stopped when it sees him
        there (or passing it). True when within near. back: backed onto it, his tail toward it."""
        log = open(os.path.expanduser(STAGE_LOG), "a")
        log.write("# %s %s\n" % (time.strftime("%H:%M:%S"), self.name))

        def look():
            pos, facing = where(cam, bar, self.name, looks=3)
            if pos is None or facing is None:
                return None
            place = place_now()
            dist = math.hypot(place[0] - pos[0], place[1] - pos[1])
            heading = facing + (math.pi if back else 0.0)  # backing: his tail leads
            err = (math.atan2(place[1] - pos[1], place[0] - pos[0]) - heading + math.pi) % (2 * math.pi) - math.pi
            log.write("%.1f  at %.0f,%.0f facing %.0f  place %.0f,%.0f  %.0f mm  off %.0f deg\n" % (
                time.time(), pos[0], pos[1], math.degrees(facing), place[0], place[1], dist, math.degrees(err)))
            log.flush()
            return dist, err, facing

        try:
            for move in range(MOVES):
                seen = look()
                if seen is None:
                    log.write("not in sight\n")
                    return False
                if seen[0] < near:
                    log.write("there\n")
                    return True
                for _ in range(24):  # the turn toward it, where he stands; which way a turn goes is seen
                    dist, err, facing = seen
                    if abs(err) < math.radians(TURNED_DEG):
                        break
                    sgn = self.sign if err > 0 else -self.sign
                    self.wheels(-sgn * TURN_WHEELS, sgn * TURN_WHEELS)
                    time.sleep(TURN_LOOK_S)
                    self.wheels(0)
                    time.sleep(0.15)
                    seen = look()
                    if seen is None:
                        return False
                    went = (seen[2] - facing + math.pi) % (2 * math.pi) - math.pi
                    if went * err < 0 and abs(went) > math.radians(8):
                        self.sign = -self.sign
                closest, rising = seen[0], 0
                while True:  # the drive, steered as he rolls
                    dist, err, _ = seen
                    if dist < near or rising >= 2:
                        break
                    steer = max(-1.0, min(1.0, STEER * err)) * self.sign * TURN_PART
                    speed = -DRIVE_WHEELS if back else DRIVE_WHEELS
                    self.wheels(speed - steer, speed + steer)
                    seen = look()
                    if seen is None:
                        break
                    rising = rising + 1 if seen[0] > closest + 5 else 0
                    closest = min(closest, seen[0])
                self.wheels(0)
                time.sleep(0.3)
            seen = look()
            ok = seen is not None and seen[0] < near
            log.write("there\n" if ok else "near\n")
            return ok
        finally:
            self.wheels(0)
            log.close()


def draw(img, bar, seen, cube, points=()):
    mm_px = core.BAR_MM / bar["w"]
    px = lambda p: (int(bar["cx"] + p[0] / mm_px), int(bar["cy"] - p[1] / mm_px))
    out = img.copy()
    for name, p in seen.items():
        cv2.circle(out, px(p), 28, (255, 255, 255), 3)
        cv2.putText(out, name, (px(p)[0] + 32, px(p)[1]), cv2.FONT_HERSHEY_SIMPLEX, 0.9, (255, 255, 255), 2)
    if cube:
        cv2.rectangle(out, (px(cube)[0] - 20, px(cube)[1] - 20), (px(cube)[0] + 20, px(cube)[1] + 20), (255, 255, 255), 2)
        cv2.circle(out, px(cube), int(CUBE_R_MM / mm_px), (255, 255, 255), 1)
    for p in points:
        cv2.drawMarker(out, px(p), (0, 255, 255), cv2.MARKER_CROSS, 24, 2)
    return out


def xpass_points(name, start, cube):
    """His three stops, from where the cube is: just before its side, just past its corner, and his spot
    beside it - on his side of it (vr_stage.sides), his middle vr_stage.side_mm out from the cube's."""
    st = core.settings("vr_stage")
    side = st.get("sides", {}).get(name) or (1 if start[1] >= cube[1] else -1)
    y = cube[1] + side * st.get("side_mm", 75)
    way = 1 if cube[0] >= start[0] else -1  # across the stage, from his charger toward the cube
    return ((cube[0] - way * (CUBE_R_MM + BODY_MM / 2), y), (cube[0] + way * CUBE_R_MM, y), (cube[0], y))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--photo", default="", help="a saved overhead picture instead of the camera (tests)")
    ap.add_argument("--out", default="", help="save the marked picture here")
    ap.add_argument("--go", action="store_true", help="each Brobot off his charger to his place beside the cube - drives the robots")
    ap.add_argument("--stay", action="store_true", help="no driving: held where they are, kept facing forward")
    ap.add_argument("--xpass", action="store_true", help="the one --only Brobot across to beside the cube, his side of it - drives him")
    ap.add_argument("--pics", default="", help="--xpass: the top view and his own camera's picture at each stop go here")
    ap.add_argument("--only", default="", choices=["", "Brobot 1", "Brobot 2"], help="drive this Brobot alone")
    args = ap.parse_args()
    cam = None
    if args.photo:
        img = cv2.imread(args.photo)
    else:
        os.dup2(os.open(os.devnull, os.O_WRONLY), 2)  # the camera's "Corrupt JPEG data" notes are harmless
        cam = Camera()
        img = cam.img
    bar = seen = cube = None
    for look in range(1 if args.photo else 6):  # the camera's first pictures can be poor: a few looks
        if look:
            time.sleep(0.5)
            img = cam.img
        if img is None:
            continue
        bar = core.arena(img)
        if bar is None:
            continue
        seen = core.find_markers(img, bar)
        cube = find_cube(img, bar)
        if cube is not None:
            break
    if cube is None and args.xpass and bar is not None:  # no cube seen: a pretend one, centre stage
        ys, xs = np.nonzero(core.stage_area(img, bar))
        if len(xs):
            cube = core.to_mm(bar, xs.mean(), ys.mean())
            print("no Vector cube seen - a pretend one centre stage")
    problem = ("no picture - is the RunCam plugged in?" if img is None else
               "no track loop in view, or no saved ruler size - is the track in the picture?" if bar is None else
               "no Vector cube on the stage - set it centre stage" if cube is None else "")
    if problem:
        print(problem)
        if cam:
            cam.close()
        return 1
    print("the cube: %.0f, %.0f mm" % cube)
    for name in ("Brobot 1", "Brobot 2"):
        at = seen.get(name)
        print("%s: %s" % (name, "%.0f, %.0f mm" % at if at else "not seen"))
    if args.out:
        cv2.imwrite(args.out, draw(img, bar, seen, cube))
        print("marked: " + args.out)
    held = []  # every Brobot GOPOD holds: none roams off while another drives

    def stop_now(signum=None, frame=None):
        """Any stop (Ctrl-C, the window closed, killed): his wheels stopped and let go first."""
        for r in held:
            r.sleep()  # stopped and asleep: awake and let go, his own personality would roam
        held.clear()
        raise KeyboardInterrupt

    for sig in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
        signal.signal(sig, stop_now)
    try:
        wants = {}
        if args.stay and cam:
            forward = math.radians(core.settings("vr_stage").get("face_deg", 0))
            for name in [n for n in ("Brobot 1", "Brobot 2") if not args.only or n == args.only]:
                if name not in seen:
                    print("%s: not seen - skipped" % name)
                    continue
                robot = StageRobot(name)
                robot.hold()
                held.append(robot)
                wants[robot] = forward
        if args.go and cam:
            mm = core.settings("vr_stage").get("ahead_mm", 305)  # about a foot out from his charger
            last = [cube]

            def place_now(start, facing):
                """About mm out from where he started, the way he faced; the cube there, beside it."""
                c = find_cube(cam.img, bar)
                if c is not None:
                    last[0] = c
                c = last[0]
                px, py = start[0] + mm * math.cos(facing), start[1] + mm * math.sin(facing)
                side = -(c[0] - px) * math.sin(facing) + (c[1] - py) * math.cos(facing)  # + the cube to his left
                along = (c[0] - px) * math.cos(facing) + (c[1] - py) * math.sin(facing)
                if abs(along) < CLEAR_MM and abs(side) < CLEAR_MM:
                    push = -(CLEAR_MM - side) if side >= 0 else CLEAR_MM + side
                    px, py = px - push * math.sin(facing), py + push * math.cos(facing)
                return px, py

            for name in [n for n in ("Brobot 1", "Brobot 2") if not args.only or n == args.only]:
                start, facing = where(cam, bar, name)
                if start is None or facing is None:
                    print("%s: not seen - skipped" % name)
                    continue
                robot = StageRobot(name)
                robot.hold()
                held.append(robot)
                robot.charger("off")  # on his charger he drives off it; off it, nothing happens
                ok = robot.go(cam, bar, lambda: place_now(start, facing))
                if ok:
                    robot.straighten(cam, bar, facing)  # squared up, back to his charger
                robot.wheels(0)  # held where he is - not let go while the other drives
                wants[robot] = facing
                print("%s: %s" % (name, "there" if ok else "near"))
        if args.xpass and cam and args.only:
            name, cube_now = args.only, [cube]
            start, facing = where(cam, bar, name)
            if start is None or facing is None:
                print("%s: not seen" % name)
                return 1
            if args.pics:
                os.makedirs(args.pics, exist_ok=True)
                for f in os.listdir(args.pics):
                    if f.endswith(".jpg"):
                        os.remove(os.path.join(args.pics, f))
            robot = StageRobot(name)
            robot.hold()
            held.append(robot)

            def stop(which, label):
                """Where he is now, said, and the top view and his own camera's picture kept."""
                c = find_cube(cam.img, bar)
                if c is not None:
                    cube_now[0] = c
                p, f = where(cam, bar, name)
                print("%s: %s - %s" % (name, label, "%.0f, %.0f mm" % p if p else "not seen"))
                if args.pics:
                    img = cam.img
                    cv2.imwrite(os.path.join(args.pics, "%s_top.jpg" % which),
                                draw(img, bar, core.find_markers(img, bar), cube_now[0], xpass_points(name, start, cube_now[0])))
                    if not robot.snap(os.path.join(args.pics, "%s_vector.jpg" % which)):
                        print("   (no picture from his own camera)")

            robot.axis("move_head", -2.0, 1.5)  # head down: his own pictures show the stage ahead, not the room
            robot.charger("off")  # on his charger he drives off it; off it, nothing happens
            stop("1", "off his charger")
            legs = (("2", "just before the cube's side", 0, False, 1.5),
                    ("3", "just past its corner", 1, False, 1.5),
                    ("4", "backed into his spot", 2, True, 1.0))
            for which, label, k, back, loose in legs:  # slip n slide: each stop near enough, the next from where he is
                robot.go(cam, bar, lambda k=k: xpass_points(name, start, cube_now[0])[k], near=FUZZY_MM * loose, back=back)
                robot.wheels(0)
                stop(which, label)
            robot.straighten(cam, bar, facing)  # squared up, the way he faced on his charger
            stop("5", "squared up")
            if args.pics:
                print("pictures: " + args.pics)
        if wants:  # they stay: held where they are, squared up again when one turns
            print("staying, facing forward - Ctrl-C ends")
            while True:
                for robot, want in wants.items():
                    robot.straighten(cam, bar, want)
                    robot.send("/api-sdk/assume_behavior_control", {"priority": "high"})  # still held
                time.sleep(STAY_LOOK_S)
    except KeyboardInterrupt:
        print("stopped")
    finally:
        for r in held:
            r.sleep()  # all done or stopped: each asleep where he is, together
        if cam:
            cam.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())

# ## EOF
