#!/usr/bin/env python3
"""GOPOD's virtual stage - an app on the VR/AR core (gopod_vr_core.py). Each Brobot is spotted by
his Lego body (Brobot 1 red, Brobot 2 blue, vr_markers), and the Vector cube on the stage, a must.
--go: each in turn, off his charger and straight ahead about a foot (vr_stage.ahead_mm), the way he
faces - no turning; the RunCam checks how far he got, one top-up if short."""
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

CUBE_ICON_MM = (18.0, 32.0)  # the light square symbol on its top
CUBE_MM = (36.0, 58.0)  # the Vector cube as the camera sees it, its sides (44 mm, 1.75 in)
FUZZY_MM = 30.0         # this near a foot ahead: there
LEG_SPEED = 60.0        # wheel speed of his moves, mm/s
REAL_START = 0.75       # how much of LEG_SPEED he really gets
CLEAR_MM = 65.0         # passing the cube: his middle at least this far from its middle
SLIP_GAP_MM = 140.0     # his treads slip: in an ease he turns as if they were this far apart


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
    """A Brobot moved straight ahead, the way he faces - no turning."""

    def sleep(self):
        """Wheels stopped, then asleep where he is (GOPOD's sleep intent) - he stays put."""
        self.wheels(0)
        self.send("/api-sdk/release_behavior_control", {})
        self.send("/api-sdk/cloud_intent", {"intent": "intent_system_sleep"})

    def ahead(self, cam, bar, start, facing, cube, mm):
        """About mm straight ahead of start, the way he faces. The cube in his way: he eases aside just
        enough to pass beside it (CLEAR_MM from its middle) - a gentle S, so he ends facing ahead. One
        top-up when the RunCam sees him short. How far he got."""
        c, s = math.cos(facing), math.sin(facing)
        along = (cube[0] - start[0]) * c + (cube[1] - start[1]) * s
        side = -(cube[0] - start[0]) * s + (cube[1] - start[1]) * c  # + the cube is to his left
        shift = 0.0
        if 0 < along < mm + 80 and abs(side) < CLEAR_MM:
            shift = -(CLEAR_MM - side) if side >= 0 else CLEAR_MM + side
        secs = mm / (LEG_SPEED * REAL_START)
        k = 0.0
        if abs(shift) > 3:
            theta = 2 * math.atan2(abs(shift), mm)
            k = min(0.5, SLIP_GAP_MM * math.sin(theta) / mm) * (1 if shift > 0 else -1)
        for turn in (k, -k):  # left wheel slower for a left ease
            self.wheels(LEG_SPEED * (1 - turn), LEG_SPEED * (1 + turn))
            time.sleep(secs / 2)
        self.wheels(0)
        time.sleep(0.4)
        pos, _ = where(cam, bar, self.name)
        if pos is None:
            return 0.0
        got = math.hypot(pos[0] - start[0], pos[1] - start[1])
        if mm - got > FUZZY_MM:
            self.wheels(LEG_SPEED)
            time.sleep((mm - got) / (LEG_SPEED * REAL_START))
            self.wheels(0)
            time.sleep(0.4)
            pos, _ = where(cam, bar, self.name)
            got = math.hypot(pos[0] - start[0], pos[1] - start[1]) if pos else got
        return got


def draw(img, bar, seen, cube):
    mm_px = core.BAR_MM / bar["w"]
    px = lambda p: (int(bar["cx"] + p[0] / mm_px), int(bar["cy"] - p[1] / mm_px))
    out = img.copy()
    for name, p in seen.items():
        cv2.circle(out, px(p), 28, (255, 255, 255), 3)
        cv2.putText(out, name, (px(p)[0] + 32, px(p)[1]), cv2.FONT_HERSHEY_SIMPLEX, 0.9, (255, 255, 255), 2)
    if cube:
        cv2.rectangle(out, (px(cube)[0] - 20, px(cube)[1] - 20), (px(cube)[0] + 20, px(cube)[1] + 20), (255, 255, 255), 2)
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--photo", default="", help="a saved overhead picture instead of the camera (tests)")
    ap.add_argument("--out", default="", help="save the marked picture here")
    ap.add_argument("--go", action="store_true", help="each Brobot off his charger and straight ahead about a foot - drives the robots")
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
            mm = core.settings("vr_stage").get("ahead_mm", 305)  # about a foot
            for name in [n for n in ("Brobot 1", "Brobot 2") if not args.only or n == args.only]:
                start, facing = where(cam, bar, name)
                if start is None or facing is None:
                    print("%s: not seen - skipped" % name)
                    continue
                robot = StageRobot(name)
                robot.hold()
                robot.charger("off")  # on his charger he drives off it; off it, nothing happens
                got = robot.ahead(cam, bar, start, facing, cube, mm)
                robot.sleep()  # he stays there, asleep - awake and let go, his own personality would roam
                robot = None
                print("%s: %.0f mm ahead" % (name, got))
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
