// The chat window's own scroll bar, on the blocks page: drag it to move, pull an end to make it longer or shorter,
// double-click to put its length back. One length for all, kept with the chat's (gopod_scroll_thumb_px).
const BAR = { width: 12, least: 30, most: 0.8, handle: 7, key: "gopod_scroll_thumb_px" };
let barLength = parseFloat(localStorage.getItem(BAR.key)) || 0;
const bars = [];
function scrollBar(ws, across, place) {
  const track = document.createElement("div"), thumb = document.createElement("div");
  track.className = "scroll-track";
  thumb.className = "scroll-thumb";
  for (const end of ["start", "end"]) {
    const h = document.createElement("div");
    h.className = `scroll-handle ${across ? "across" : "down"} ${end}`;
    h.dataset.end = end;
    h.style[across ? "width" : "height"] = BAR.handle + "px";
    thumb.append(h);
  }
  track.append(thumb);
  document.body.append(track);
  const [start, size] = across ? ["left", "width"] : ["top", "height"];
  const where = () => {  // how far it's scrolled, how far it can be, and how much of it shows
    const all = ws.getMetricsManager().getScrollMetrics(), view = ws.getMetricsManager().getViewMetrics();
    const blocks = ws.getMetricsManager().getContentMetrics();
    const fits = blocks[start] >= view[start] && blocks[start] + blocks[size] <= view[start] + view[size];  // all of it shows: no bar
    return { at: view[start] - all[start], max: fits ? 0 : all[size] - view[size], from: all[start], share: view[size] / all[size], view: view[size] };
  };
  const go = (to) => {
    const { from, max } = where(), px = -(from + Math.max(0, Math.min(max, to)));
    if (across) ws.scroll(px, ws.scrollY); else ws.scroll(ws.scrollX, px);
    show();
  };
  const show = () => {
    const { at, max, share } = where(), box = place();
    track.style.display = max > 1 && box.length > 40 ? "block" : "none";
    if (max <= 1) return;
    Object.assign(track.style, { left: box.x + "px", top: box.y + "px", [across ? "width" : "height"]: box.length + "px", [across ? "height" : "width"]: BAR.width + "px" });
    const length = Math.min(box.length, Math.max(BAR.least, Math.min(box.length * BAR.most, barLength || box.length * share)));
    thumb.style[size] = length + "px";
    thumb.style[start] = (box.length - length) * Math.max(0, Math.min(1, at / max)) + "px";
  };
  let drag = null;
  const point = (e) => (across ? e.clientX : e.clientY);
  thumb.onpointerdown = (e) => {
    drag = { end: e.target.dataset.end, from: point(e), start: parseFloat(thumb.style[start]) || 0, length: parseFloat(thumb.style[size]) };
    thumb.setPointerCapture(e.pointerId);
    thumb.classList.add("dragging");
    e.preventDefault();
  };
  thumb.onpointermove = (e) => {
    if (!drag) return;
    const moved = point(e) - drag.from, room = place().length;
    if (drag.end) {
      barLength = drag.end === "end" ? Math.min(room - drag.start, drag.length + moved) : Math.min(drag.start + drag.length, drag.length - moved);
      barLength = Math.max(BAR.least, barLength);
      showBars();
    } else go(((drag.start + moved) / Math.max(1, room - drag.length)) * where().max);
  };
  thumb.onpointerup = thumb.onpointercancel = () => {
    if (drag?.end) localStorage.setItem(BAR.key, Math.round(barLength));
    drag = null;
    thumb.classList.remove("dragging");
  };
  thumb.ondblclick = () => { barLength = 0; localStorage.removeItem(BAR.key); showBars(); };
  track.onpointerdown = (e) => {  // beside the thumb: a page that way
    if (e.target !== track) return;
    const { at, view } = where();
    go(at + (point(e) < thumb.getBoundingClientRect()[start] ? -0.9 : 0.9) * view);
  };
  bars.push(show);
}
const showBars = () => bars.forEach((show) => show());
// The blocks to pick from, and the page itself: down, and across.
const area = () => document.getElementById("blocks").getBoundingClientRect();
const picker = () => (workspace.getFlyout()?.isVisible() ? workspace.getFlyout().getWidth() : 0);
scrollBar(workspace, false, () => ({ x: area().right - BAR.width - 4, y: area().top + 10, length: area().height - 36 }));
scrollBar(workspace, true, () => ({ x: area().left + picker() + 10, y: area().bottom - BAR.width - 4, length: area().width - picker() - 36 }));
scrollBar(workspace.getFlyout().getWorkspace(), false, () => ({ x: area().left + picker() - BAR.width - 2, y: area().top + 10, length: picker() ? area().height - 20 : 0 }));
for (const ws of [workspace, workspace.getFlyout().getWorkspace()]) ws.addChangeListener(() => requestAnimationFrame(showBars));
for (const what of ["wheel", "pointermove"]) el("blocks").addEventListener(what, () => requestAnimationFrame(showBars), { passive: true, capture: true });
addEventListener("resize", () => requestAnimationFrame(showBars));
requestAnimationFrame(showBars);
