#!/usr/bin/env python3
"""GOPOD's virtual stage - an app on the VR/AR core (gopod_vr_core.py). Each Brobot is spotted by
his Lego body (Brobot 1 red, Brobot 2 blue, vr_markers). His spot on stage (vr_stage): either side
of the Vector cube, a must, up and down the table - his own side, no crossing: Brobot 2 the far side,
Brobot 1 the near side, as their chargers are. --go: each in turn, off his charger and driven there, the air hockey's way (short legs,
small turns, looking again); his facing is toward his yellow head, else the way his marker moves."""
import argparse
import math
import os
import signal
import sys
import threading
import time

import cv2
import numpy as np

import gopod_vr_core as core
import gopod_vr_air_hockey as hockey

CUBE_MM = (36.0, 58.0)  # the Vector cube as the camera sees it, its sides (44 mm, 1.75 in)
FUZZY_MM = 30.0         # this near his spot: there
FACE_DEG = 15.0         # facing within this of the way he should: fine
PARK_TRIES = 8          # looks and moves at most
NEAR_MM = 80.0          # this near but not there: straight onto it
STAGE_MM = 110.0        # not in line with his spot: he first goes this far behind it
LEG_SPEED = 60.0        # wheel speed of his moves, mm/s
REAL_START = 0.75       # how much of LEG_SPEED he really gets, to start with (then from what he did)
TURN_SPEED = 60.0       # wheel speed of a turn on the spot
TURN_MOST = math.radians(80.0)  # the most of one turn before a look
TURN_RATE_START = math.radians(35.0)  # how fast that turns him, to start with (then from what he did)
BODY_BACK_MM = 30.0     # his marker sits on his back, this far behind his middle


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
    return best[1] if best else None


def spots(img, bar, seen):
    """Each Brobot's spot on stage (mm), and the cube - a must: no cube, no spots. Either side of it, up and
    down the table (vr_stage.side_mm): no crossing - whoever is further up the table now takes the far side;
    not both seen, vr_stage.sides."""
    st = core.settings("vr_stage")
    cube = find_cube(img, bar)
    if cube is None:
        return {}, None
    sides = dict(st.get("sides", {}))
    if len(sides) == 2 and all(n in seen for n in sides):
        near, far = sorted(sides, key=lambda n: seen[n][1])
        sides = {near: -1, far: 1}
    return {name: (cube[0] - BODY_BACK_MM, cube[1] + side * st.get("side_mm", 75)) for name, side in sides.items()}, cube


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
    the first that shows both; None, None when none do."""
    for _ in range(looks):
        img = cam.img
        p = core.find_markers(img, bar).get(name)
        f = core.find_facing(img, bar, p) if p else None
        if f is not None:
            return p, f
        time.sleep(0.1)
    return None, None


class StageRobot(hockey.Robot):
    """A Brobot parked by a look from above, from wherever he is on the stage: in line behind his spot,
    one smooth S-curve, like parallel parking, that ends on his spot facing the way he should; anywhere
    else, first straight to a point behind his spot. Another look after each move: close enough
    (FUZZY_MM), done; else on from there, what his wheels and turns really did folded in."""

    sign, real, rate = 1, REAL_START, TURN_RATE_START

    def sleep(self):
        """Wheels stopped, then asleep where he is (GOPOD's sleep intent) - he stays put."""
        self.wheels(0)
        self.send("/api-sdk/release_behavior_control", {})
        self.send("/api-sdk/cloud_intent", {"intent": "intent_system_sleep"})

    def turn_by(self, cam, bar, err, facing):
        """One turn on the spot by err (radians, counter-clockwise from above when positive); which way
        and how fast he really turned, from the look after, is used from then on."""
        err = max(-TURN_MOST, min(TURN_MOST, err))  # a big turn in pieces: a look between, so none is misread
        sgn = self.sign if err > 0 else -self.sign
        secs = abs(err) / self.rate
        self.wheels(-sgn * TURN_SPEED, sgn * TURN_SPEED)
        time.sleep(secs)
        self.wheels(0)
        time.sleep(0.4)
        _, after = where(cam, bar, self.name)
        if after is not None:
            went = (after - facing + math.pi) % (2 * math.pi) - math.pi
            if went * err < 0 and abs(went) > math.radians(5):
                self.sign = -self.sign
            elif abs(went) > math.radians(5):
                self.rate = max(math.radians(15), min(math.radians(120), abs(went) / secs))

    def s_curve(self, ahead, aside):
        """ahead mm forward and aside mm to his left (negative: right), ending facing as he started: two
        equal arcs, the first toward the side, the second back - a parallel park's move."""
        if abs(aside) < 5:
            self.wheels(LEG_SPEED)
            time.sleep(ahead / (LEG_SPEED * self.real))
            self.wheels(0)
            return
        theta = 2 * math.atan2(abs(aside), ahead)
        r = ahead / (2 * math.sin(theta))
        gap = 2 * TURN_SPEED * self.real / self.rate  # his treads slip: the gap his turns really show
        k = min(0.9, gap / (2 * r))
        secs = r * theta / (LEG_SPEED * self.real)
        side = 1 if aside > 0 else -1
        for turn in (side, -side):  # left wheel slower for a left arc
            self.wheels(LEG_SPEED * (1 - turn * k), LEG_SPEED * (1 + turn * k))
            time.sleep(secs)
        self.wheels(0)

    def drive_to(self, cam, bar, point):
        """Straight to a point (mm): turned to face it, then one straight run."""
        for _ in range(5):
            pos, facing = where(cam, bar, self.name)
            if pos is None:
                return
            err = (math.atan2(point[1] - pos[1], point[0] - pos[0]) - facing + math.pi) % (2 * math.pi) - math.pi
            if abs(err) <= math.radians(FACE_DEG):
                break
            self.turn_by(cam, bar, err, facing)
        else:
            return
        dist = math.hypot(point[0] - pos[0], point[1] - pos[1])
        self.wheels(LEG_SPEED)
        time.sleep(dist / (LEG_SPEED * self.real))
        self.wheels(0)
        time.sleep(0.4)
        after, _ = where(cam, bar, self.name)
        if after is not None and dist > 40:
            went = math.hypot(after[0] - pos[0], after[1] - pos[1])
            self.real = max(0.4, min(1.3, self.real * went / dist))

    def park(self, cam, bar, spot, want):
        """Onto his spot (mm) facing want (radians), from anywhere on the stage: True when within FUZZY_MM
        and FACE_DEG. In line behind his spot: the glide in. Anywhere else: first straight to a point
        STAGE_MM behind his spot, then the glide."""
        c, s = math.cos(want), math.sin(want)
        for _ in range(PARK_TRIES):
            pos, facing = where(cam, bar, self.name)
            if pos is None:
                print("%s: lost sight of him - stopped" % self.name)
                return False
            ahead = (spot[0] - pos[0]) * c + (spot[1] - pos[1]) * s
            aside = -(spot[0] - pos[0]) * s + (spot[1] - pos[1]) * c
            off = (want - facing + math.pi) % (2 * math.pi) - math.pi
            if math.hypot(ahead, aside) < FUZZY_MM:
                if abs(off) < math.radians(FACE_DEG):
                    return True
                self.turn_by(cam, bar, off, facing)
                continue
            if math.hypot(ahead, aside) < NEAR_MM:  # just off: straight onto it, then turned
                self.drive_to(cam, bar, spot)
                continue
            if ahead < 2 * abs(aside) or ahead < 30:  # not in line behind his spot: get there first
                self.drive_to(cam, bar, (spot[0] - STAGE_MM * c, spot[1] - STAGE_MM * s))
                continue
            if abs(off) > math.radians(FACE_DEG):
                self.turn_by(cam, bar, off, facing)
                continue
            self.s_curve(ahead, aside)
            time.sleep(0.4)
            after, _ = where(cam, bar, self.name)
            if after is not None:
                went = (after[0] - pos[0]) * c + (after[1] - pos[1]) * s
                if went > 20:
                    self.real = max(0.4, min(1.3, self.real * went / ahead))
        pos, facing = where(cam, bar, self.name)
        return pos is not None and math.hypot(spot[0] - pos[0], spot[1] - pos[1]) < FUZZY_MM


def draw(img, bar, seen, places, cube):
    mm_px = core.BAR_MM / bar["w"]
    px = lambda p: (int(bar["cx"] + p[0] / mm_px), int(bar["cy"] - p[1] / mm_px))
    out = img.copy()
    for name, p in seen.items():
        cv2.circle(out, px(p), 28, (255, 255, 255), 3)
        cv2.putText(out, name, (px(p)[0] + 32, px(p)[1]), cv2.FONT_HERSHEY_SIMPLEX, 0.9, (255, 255, 255), 2)
    for name, p in places.items():
        cv2.drawMarker(out, px(p), (255, 255, 255), cv2.MARKER_CROSS, 40, 3)
    if cube:
        cv2.rectangle(out, (px(cube)[0] - 20, px(cube)[1] - 20), (px(cube)[0] + 20, px(cube)[1] + 20), (255, 255, 255), 2)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--photo", default="", help="a saved overhead picture instead of the camera (tests)")
    ap.add_argument("--out", default="", help="save the marked picture here")
    ap.add_argument("--go", action="store_true", help="each Brobot off his charger and onto his spot - drives the robots")
    ap.add_argument("--only", default="", choices=["", "Brobot 1", "Brobot 2"], help="drive this Brobot alone")
    args = ap.parse_args()
    cam = None
    if args.photo:
        img = cv2.imread(args.photo)
    else:
        os.dup2(os.open(os.devnull, os.O_WRONLY), 2)  # the camera's "Corrupt JPEG data" notes are harmless
        cam = Camera()
        img = cam.img
    bar = seen = places = cube = None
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
        places, cube = spots(img, bar, seen)
        if cube is not None:
            break
    problem = ("no picture - is the RunCam plugged in?" if img is None else
               "no track loop in view, or no saved ruler size - is the track in the picture?" if bar is None else
               "no Vector cube on the stage - set it centre stage" if cube is None else "")
    if problem:
        print(problem)
        if cam:
            cam.close()
        return 1
    print("the cube: %.0f, %.0f mm" % cube)
    for name, p in places.items():
        at = seen.get(name)
        print("%s: %s -> his spot %.0f, %.0f mm" % (name, "%.0f, %.0f mm" % at if at else "not seen", p[0], p[1]))
    if args.out:
        cv2.imwrite(args.out, draw(img, bar, seen, places, cube))
        print("marked: " + args.out)
    robot = None

    def stop_now(signum=None, frame=None):
        """Any stop (Ctrl-C, the window closed, killed): his wheels stopped and let go first."""
        if robot:
            robot.sleep()  # stopped and asleep: awake and let go, his own personality would roam
        raise KeyboardInterrupt

    for sig in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
        signal.signal(sig, stop_now)
    try:
        if args.go and cam:
            for name, place in places.items():
                if args.only and name != args.only:
                    continue
                if name not in seen:
                    print("%s: not seen - skipped" % name)
                    continue
                robot = StageRobot(name)
                robot.hold()
                _, start = where(cam, bar, name)
                robot.charger("off")  # on his charger he drives off it; off it, nothing happens
                ok = robot.park(cam, bar, place, start if start is not None else 0.0)  # facing as on his charger
                robot.sleep()  # he stays on his spot, asleep - awake and let go, his own personality would roam
                robot = None
                print("%s: %s" % (name, "on his spot" if ok else "near his spot"))
    except KeyboardInterrupt:
        print("stopped")
    finally:
        if robot:
            robot.sleep()  # Ctrl-C: stopped and asleep
        if cam:
            cam.close()
    return 0


if __name__ == "__main__":
    sys.exit(main())

# ## EOF
