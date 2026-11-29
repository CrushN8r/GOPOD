#!/usr/bin/env python3
"""GOPOD VR/AR core - the overhead camera, the arena (the ruler bar's scale) and each Brobot's
marker by its colour. Apps (the air hockey, the stage) sit on top; the core never names a game.
Values: the settings folder's vr_markers block."""
import glob
import json
import math
import os
import sys

import cv2
import numpy as np

CAMERA_GLOB = "usb-Wasintek_Wasintek_camera_*-video-index0"  # the RunCam, by name
ANCHOR_FILE = "~/.gopod_air_hockey_anchor.json"  # the arena, locked (the camera moved: find it again)
BAR_MM = 304.8            # the ruler's black bar: 12 inches
BAR_DARK = 115            # the bar reads mid-grey under this light (~90; the table ~170)
TRACK_HSV = [((168, 100, 150), (179, 255, 255)), ((0, 100, 150), (11, 255, 255))]  # the orange track (its red corners too): the arena's wall
SETTINGS_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "webroot", "gopod_settings")


def settings(block):
    """One block of the settings folder (its files read as one)."""
    out = {}
    for f in sorted(glob.glob(os.path.join(SETTINGS_DIR, "*.json"))):
        try:
            out.update(json.load(open(f)))
        except (OSError, ValueError):
            pass
    return out.get(block, {})


def open_camera():
    found = glob.glob(os.path.join("/dev/v4l/by-id", CAMERA_GLOB))
    if not found:
        sys.exit("no RunCam found")
    cap = cv2.VideoCapture(found[0], cv2.CAP_V4L2)
    cap.set(cv2.CAP_PROP_FOURCC, cv2.VideoWriter_fourcc(*"MJPG"))
    cap.set(cv2.CAP_PROP_FRAME_WIDTH, 1920)  # 1080p: the bar stands clear of the speaker
    cap.set(cv2.CAP_PROP_FRAME_HEIGHT, 1080)
    cap.set(cv2.CAP_PROP_FPS, 30)
    return cap


def one_frame(cap, frames=15):
    """A frame once the exposure has settled (the first ones come before it does)."""
    ok, img = False, None
    for _ in range(frames):
        ok, img = cap.read()
    return img if ok else None


def find_bar(img):
    """The ruler's dark band: darker than the table just above it and the ruler's light body just
    below it (whatever the light across the frame) - the longest such level band low in the frame."""
    h, w = img.shape[:2]
    g = cv2.GaussianBlur(cv2.cvtColor(img, cv2.COLOR_BGR2GRAY), (3, 3), 0).astype(np.int16)
    up, down = np.zeros_like(g), np.zeros_like(g)
    up[20:], down[:-20] = g[:-20], g[20:]
    band = ((up - g > 25) & (down - g > 15)).astype(np.uint8) * 255
    band[: h // 3, :] = 0
    band = cv2.morphologyEx(band, cv2.MORPH_CLOSE, np.ones((3, 15), np.uint8))
    band = cv2.morphologyEx(band, cv2.MORPH_OPEN, np.ones((1, max(20, int(0.06 * w))), np.uint8))  # long level runs only
    best = None
    for c in cv2.findContours(band, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)[0]:
        x, y, bw, bh = cv2.boundingRect(c)
        if bw < w * 0.12 or bh == 0 or bw / bh < 8:
            continue
        if best is None or bw > best[2]:
            best = (x, y, bw, bh)
    if best is None:
        return None
    x, y, bw, bh = best
    return {"x": int(x), "y": int(y), "w": int(bw), "h": int(bh), "cx": int(x + bw / 2), "cy": int(y + bh / 2)}


def find_bar_edge(img, near):
    """The ruler's bar where it was last saved (near), moved a little: its long top edge - the light
    table above, its dark bar below - found column by column, so something dark against it (the
    speaker) doesn't hide it and the lens's curve doesn't break it."""
    g = cv2.GaussianBlur(cv2.cvtColor(img, cv2.COLOR_BGR2GRAY), (5, 5), 0).astype(np.int16)
    x0, x1 = max(0, near["x"] - 80), min(g.shape[1], near["x"] + near["w"] + 80)
    y0, y1 = max(0, near["y"] - 80), min(g.shape[0] - 8, near["y"] + 40)
    drop = g[y0 + 8:y1 + 8, x0:x1] - g[y0:y1, x0:x1]
    drop[g[y0:y1, x0:x1] <= 140] = 0  # the edge's top is the light table
    rows = np.argmin(drop, axis=0).astype(np.uint8)
    ok = cv2.medianBlur((drop.min(axis=0) < -25).astype(np.uint8).reshape(1, -1) * 255, 21).ravel() > 0
    rows = y0 + cv2.medianBlur(rows.reshape(1, -1), 21).ravel().astype(int)  # a stray column doesn't break it
    best, a = None, None
    for x in range(len(rows) + 1):
        good = x < len(rows) and ok[x] and (a is None or abs(int(rows[x]) - int(rows[x - 1])) <= 3)
        if good and a is None:
            a = x
        elif not good and a is not None:
            if best is None or x - a > best[1] - best[0]:
                best = (a, x)
            a = x if x < len(rows) and ok[x] else None
    if best is None or best[1] - best[0] < 0.8 * near["w"]:
        return None
    a, b = best
    y = int(np.median(rows[a:b]))
    return {"x": int(x0 + a), "y": y + 6, "w": int(b - a), "h": near["h"], "cx": int(x0 + (a + b) / 2), "cy": int(y + 6 + near["h"] / 2)}


def arena(img, recalibrate=False):
    """The arena: always the ruler, found in this very frame - the one stable reference. Only when it
    can't be seen: the saved arena (its edge searched near where it was)."""
    live = find_bar(img)
    if live is not None:
        return live
    anchor = os.path.expanduser(ANCHOR_FILE)
    saved = json.load(open(anchor)) if os.path.exists(anchor) and not recalibrate else {}
    if not saved:
        return None
    edge = find_bar_edge(img, saved)
    bar = dict(saved)
    if edge:
        bar["y"], bar["cy"] = edge["y"], edge["y"] + saved["h"] // 2
    return bar


def to_mm(bar, px, py):
    """A pixel as mm from the ruler's middle: x right, y up the table."""
    mm_px = BAR_MM / bar["w"]
    return (px - bar["cx"]) * mm_px, (bar["cy"] - py) * mm_px


def track_near(img):
    """The track (its long runs of orange and red), grown a little: a piece touching it is the track."""
    hsv = cv2.cvtColor(img, cv2.COLOR_BGR2HSV)
    wall = sum(cv2.inRange(hsv, np.array(lo), np.array(hi)) for lo, hi in TRACK_HSV).astype(np.uint8)
    n, labels, stats, _ = cv2.connectedComponentsWithStats((wall > 0).astype(np.uint8))
    big = np.isin(labels, [k for k in range(1, n) if stats[k, cv2.CC_STAT_AREA] > 3000])
    return cv2.dilate(big.astype(np.uint8), np.ones((9, 9), np.uint8)) > 0


def stage_area(img, bar):
    """The stage: row by row, between the track's left and right sides (carried down to the ruler,
    where the track stops) - a mask."""
    hsv = cv2.cvtColor(img, cv2.COLOR_BGR2HSV)
    wall = (sum(cv2.inRange(hsv, np.array(lo), np.array(hi)) for lo, hi in TRACK_HSV) > 0).astype(np.uint8)
    n, labels, stats, _ = cv2.connectedComponentsWithStats(wall)
    wall = np.isin(labels, [k for k in range(1, n) if stats[k, cv2.CC_STAT_AREA] > 3000])  # the track's long runs, not a red piece
    h, w = wall.shape
    area = np.zeros((h, w), bool)
    left, right = None, None
    for y in range(h):
        xs = np.nonzero(wall[y])[0]
        l, r = xs[xs < bar["cx"]], xs[xs > bar["cx"]]
        if len(l) and len(r):
            left, right = l.max(), r.min()
        if left is not None and y > 0:
            area[y, left:right] = True
    return area


def find_markers(img, bar, markers=None):
    """Each Brobot's marker (vr_markers: his colour's hsv ranges, a compact piece of size_mm):
    {name: (x_mm, y_mm)} for each one seen."""
    cfg = markers if markers is not None else settings("vr_markers")
    lo_mm, hi_mm = cfg.get("size_mm", [10, 60])
    fill_min = cfg.get("fill_min", 0.45)
    mm_px = BAR_MM / bar["w"]
    hsv = cv2.cvtColor(img, cv2.COLOR_BGR2HSV)
    seen = {}
    track = track_near(img)
    stage = stage_area(img, bar)
    for name, m in cfg.get("brobots", {}).items():
        mask = np.zeros(hsv.shape[:2], np.uint8)
        for lo, hi in m["hsv"]:
            mask |= cv2.inRange(hsv, np.array(lo), np.array(hi))
        mask = cv2.morphologyEx(mask, cv2.MORPH_OPEN, np.ones((3, 3), np.uint8))
        best = None
        for c in cv2.findContours(mask, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)[0]:
            (cx, cy), (rw, rh), _ = cv2.minAreaRect(c)
            long_mm, short_mm = max(rw, rh) * mm_px, min(rw, rh) * mm_px
            fill = cv2.contourArea(c) / max(1.0, rw * rh)
            if not (lo_mm <= long_mm <= hi_mm and short_mm >= lo_mm / 2 and fill >= fill_min):
                continue  # a strip of the track, a speck: not his piece
            if not stage[int(cy), int(cx)]:
                continue  # outside the track's two sides: off the stage
            if track[int(cy), int(cx)]:
                continue  # part of the track (its red corners are his red)
            if "top_mm" in bar and to_mm(bar, cx, cy)[1] > bar["top_mm"] + cfg.get("past_top_mm", 40.0):
                continue  # beyond the table's far edge: the room
            if to_mm(bar, cx, cy)[1] < -cfg.get("below_ruler_mm", 80.0):
                continue  # below the chargers (beside the ruler): off the stage
            if best is None or cv2.contourArea(c) > best[0]:
                best = (cv2.contourArea(c), cx, cy)
        if best:
            seen[name] = to_mm(bar, best[1], best[2])
    return seen


def find_facing(img, bar, marker, cfg=None):
    """His facing (radians, 0 along x, pi/2 up the table) from the small piece next to his marker
    (vr_markers.facing: its hsv, how near; his front is away from it), or None when it isn't seen."""
    f = (cfg if cfg is not None else settings("vr_markers")).get("facing", {})
    if not f or marker is None:
        return None
    mm_px = BAR_MM / bar["w"]
    r = int(f.get("near_mm", 40.0) / mm_px)
    mx, my = int(bar["cx"] + marker[0] / mm_px), int(bar["cy"] - marker[1] / mm_px)
    x0, y0 = max(0, mx - r), max(0, my - r)
    hsv = cv2.cvtColor(img[y0:my + r, x0:mx + r], cv2.COLOR_BGR2HSV)
    mask = np.zeros(hsv.shape[:2], np.uint8)
    for lo, hi in f["hsv"]:
        mask |= cv2.inRange(hsv, np.array(lo), np.array(hi))
    best = None
    for c in cv2.findContours(mask, cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_SIMPLE)[0]:
        a = cv2.contourArea(c)
        if f.get("min_px", 40) <= a <= f.get("max_px", 400) and (best is None or a > best[0]):
            mo = cv2.moments(c)
            best = (a, x0 + mo["m10"] / max(1e-6, mo["m00"]), y0 + mo["m01"] / max(1e-6, mo["m00"]))
    if best is None:
        return None
    bx, by = to_mm(bar, best[1], best[2])
    return math.atan2(marker[1] - by, marker[0] - bx)  # from the small piece through his marker


# ## EOF
