# Wave call: the robot feeds

- **summary:** Six robot camera feeds in a ring: numpad + and - step the vision chip (the Coral) through them; the selected feed shows big, the rest as thumbnails.

---

The golden guts of the demo page's -/+ rotation, kept here for the wave call. Not built yet.

## How it works

1. **The ring** is the wave call's lineup, spots 1 to 6 left to right (`lineup_default` in
   [knobs.json](knobs.json)): the same order the wave runs.
2. **numpad +** steps the vision chip to the next feed, **numpad -** to the one before. The ring
   wraps: + on spot 6 goes to spot 1, - on spot 1 goes to spot 6.
3. **Only feeds that are there are in the ring.** A spot with no robot, or a robot whose feed isn't
   connected, is skipped by + and -, the same way the wave keeps an empty spot's beat empty.
4. **The selected feed** goes to the vision chip, and its marked-up frame shows big, with what it
   sees listed under it. The page names the source: "Vision chip source: Brobot 1 (spot 1)".
5. **Every feed** shows as a thumbnail with its robot's name and status. A missing one shows
   "{robot} feed not connected", never a broken picture.
6. **The page and the keys agree:** the selected feed is kept in one small state file, so a page
   reload lands on the same feed.

## The rotation (from the demo page)

```js
function rotateVisualSource(direction){
  const ring = RING.filter(id => cameras.some(camera => camera.id === id)); // present feeds only
  if(!ring.length) return;
  const currentIndex = Math.max(0, ring.indexOf(selectedId));
  selectedId = ring[(currentIndex + direction + ring.length) % ring.length];
  render();
}
document.addEventListener("keydown", event => {
  if(event.code === "NumpadAdd" || event.key === "+"){ event.preventDefault(); rotateVisualSource(1); }
  if(event.code === "NumpadSubtract" || event.key === "-"){ event.preventDefault(); rotateVisualSource(-1); }
});
```

## The six feeds

| Spot (default) | Robot | Camera |
|---|---|---|
| 1 | Brobot 1 | Vector camera |
| 2 | Brobot 2 | Vector camera |
| 3 | Cozmo 1 (Git Repo) | Cozmo camera, through T95 box 1 |
| 4 | Cozmo 2 (Cache PYC) | Cozmo camera, through T95 box 2 |
| 5 | Scout 1 (INTEL 404 PNFH) | Scout camera (1080p, 120°, night vision): JPEG frames on `CoreNode/jpg` |
| 6 | Scout 2 (INTEL 404 PNFT) | Scout camera, the same way |

A Scout's frames come the same way as its mic: GOPOD's own Scout client (`scout_ros.py`, in the
Scout tools) already reads the `roller_eye/frame` message; the camera is the `CoreNode/jpg` topic
instead of the mic's. No extra driver needed.

numpad + and - are free: no GOPOD key uses them yet.
