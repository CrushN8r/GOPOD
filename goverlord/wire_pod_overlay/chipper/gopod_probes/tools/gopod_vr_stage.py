#!/usr/bin/env python3
"""GOPOD's virtual stage - an app on the VR/AR core (gopod_vr_core.py). Each Brobot is spotted by
his Lego body (Brobot 1 red, Brobot 2 blue, vr_markers), and the Vector cube on the stage, a must.
--go: each in turn, off his charger to his place, about a foot out from it (vr_stage.ahead_mm) - beside
the cube when it's there: he looks via the RunCam, nudges, looks again, until he's there."""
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
FUZZY_MM = 30.0         # this near his place: there
CLEAR_MM = 65.0         # beside the cube: his middle at least this far from its middle
STAGE_LOG = "~/.gopod_stage_last.log"  # each look and nudge, to read back after a run
NUDGES = 60             # looks and nudges at most
NUDGE_S = 0.4           # each nudge this long, then a look
NUDGE_SPEED = 50.0      # wheel speed of a nudge
TURN_PART = 40.0        # wheel speed a full steer adds and takes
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
    """A Brobot that looks and nudges: each round the RunCam shows where he is, which way he faces and
    where the cube is; his place is worked out from that look; a short best-guess nudge toward it; look
    again - rinse and repeat until he's there. Nothing about his wheels is assumed: which way a steer
    turns him is seen too."""

    sign, flips = 1, 0

    def sleep(self):
        """Wheels stopped, then asleep where he is (GOPOD's sleep intent) - he stays put."""
        self.wheels(0)
        self.send("/api-sdk/release_behavior_control", {})
        self.send("/api-sdk/cloud_intent", {"intent": "intent_system_sleep"})

    def go(self, cam, bar, place_now):
        """Nudged onto place_now() (mm, asked afresh each look): True when within FUZZY_MM."""
        last, log = None, open(os.path.expanduser(STAGE_LOG), "a")
        log.write("# %s %s\n" % (time.strftime("%H:%M:%S"), self.name))
        for _ in range(NUDGES):
            pos, facing = where(cam, bar, self.name)
            if pos is None or facing is None:
                log.write("%.1f  not in sight (marker %s)\n" % (time.time(), "seen" if pos else "not seen"))
                log.close()
                print("%s: not in sight - stopped" % self.name)
                return False
            place = place_now()
            dist = math.hypot(place[0] - pos[0], place[1] - pos[1])
            if dist < FUZZY_MM:
                log.write("there\n")
                log.close()
                return True
            err = (math.atan2(place[1] - pos[1], place[0] - pos[0]) - facing + math.pi) % (2 * math.pi) - math.pi
            if last is not None and abs(last[1]) > 0.2:  # did the last steer turn him the way asked?
                went = (facing - last[0] + math.pi) % (2 * math.pi) - math.pi
                self.flips = self.flips + 1 if went * last[1] < 0 and abs(went) > math.radians(4) else 0
                if self.flips >= 2:
                    self.sign, self.flips = -self.sign, 0
            steer = max(-1.0, min(1.0, STEER * err)) * self.sign
            speed = 0.0 if abs(err) > math.radians(60) else NUDGE_SPEED  # well off: turn where he stands
            log.write("%.1f  at %.0f,%.0f facing %.0f  place %.0f,%.0f  off %.0f deg  wheels %.0f,%.0f\n" % (
                time.time(), pos[0], pos[1], math.degrees(facing), place[0], place[1], math.degrees(err),
                speed - steer * TURN_PART, speed + steer * TURN_PART))
            log.flush()
            self.wheels(speed - steer * TURN_PART, speed + steer * TURN_PART)
            time.sleep(NUDGE_S)
            self.wheels(0)
            time.sleep(0.15)
            last = (facing, steer * self.sign)
        log.close()
        return False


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
                robot.charger("off")  # on his charger he drives off it; off it, nothing happens
                ok = robot.go(cam, bar, lambda: place_now(start, facing))
                robot.sleep()  # he stays there, asleep - awake and let go, his own personality would roam
                robot = None
                print("%s: %s" % (name, "there" if ok else "near"))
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
