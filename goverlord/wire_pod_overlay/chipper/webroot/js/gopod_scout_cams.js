// scout-cams.html, from the wdtm demo - four thumbnails: each Scout's camera and the RunCam
// (/api-sdk/gopod_scout_cam), and the Vision Chip - the Edge TPU's look at the selected camera,
// with the objects' boxes (/api-sdk/gopod_scout_tpu), every tpu_every_seconds. numpad + and -
// (or a click on a camera) pick the camera, round and round: + 1, 2, 3, 1; - 3, 2, 1, 3. Each
// camera's fps box (fps_min to fps_max) changes its own rate on the fly. A camera that isn't
// sending shows its placeholder - its name and why (/api-sdk/gopod_scout_cam_state, every
// state_every_seconds) - and its picture again once it sends. The cameras, the Scouts
// named by their guards' cards, the page's words (scout_cams.* on the system texts card) and the
// timing (scouts.cams, 10_robots.json): /api-sdk/gopod_scout_cams.
(function () {
  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text) e.textContent = text;
    return e;
  }
  function byId(id) { return document.getElementById(id); }
  var texts = {};
  function t(key, vars) { // a card line, each {name} filled
    var s = texts[key] || "";
    Object.keys(vars || {}).forEach(function (k) { s = s.split("{" + k + "}").join(vars[k]); });
    return s;
  }
  function start(cams) {
    texts = cams.texts || {};
    document.title = "GOPOD " + t("title");
    byId("cams-title").textContent = t("title");
    byId("cams").setAttribute("aria-label", t("cameras"));
    byId("chip-title").textContent = t("chip");
    byId("chip-status").textContent = t("starting");
    byId("chip-frame").alt = t("chip_picture");
    byId("chip-source-label").textContent = t("source");
    byId("chip-keys-label").textContent = t("keys");
    byId("chip-keys").textContent = t("keys_do");
    byId("chip-objects-label").textContent = t("objects");
    byId("chip-updated-label").textContent = t("updated");
    var names = {}, scouts = [], cards = {}, selected = 0;
    var low = Number(cams.fps_min) || 3, high = Number(cams.fps_max) || 30;
    var first = Math.max(low, Math.min(high, Number(cams.live_fps) || low));
    var stateEvery = Math.max(0.5, Number(cams.state_every_seconds) || 2) * 1000;
    (cams.scouts || []).forEach(function (s) { scouts.push(s.scout); names[s.scout] = s.name; });
    function feed(scout, fps) {
      return "/api-sdk/gopod_scout_cam?scout=" + encodeURIComponent(scout) + "&fps=" + fps;
    }
    function pick(i) {
      if (!scouts.length) return;
      selected = (i + scouts.length) % scouts.length;
      scouts.forEach(function (s, n) { cards[s].classList.toggle("is-chip", n === selected); });
      byId("chip-source").textContent = names[scouts[selected]];
    }
    scouts.forEach(function (scout, n) {
      var card = el("article", "cam"), img = el("img"), line = el("p"), label = el("label", "", t("fps") + " ");
      var box = el("input"), wait = el("div", "cam-wait"), why = el("span", "", t("starting")), broken = false;
      wait.appendChild(el("strong", "", names[scout]));
      wait.appendChild(why);
      card.classList.add("is-waiting");
      img.addEventListener("error", function () { broken = true; card.classList.add("is-waiting"); });
      img.alt = t("camera", { name: names[scout] });
      img.src = feed(scout, first);
      box.type = "number";
      box.min = low;
      box.max = high;
      box.step = 1;
      box.value = first;
      box.addEventListener("change", function () { // this camera only
        var fps = Math.round(Math.max(low, Math.min(high, Number(box.value) || first)));
        box.value = fps;
        img.src = feed(scout, fps);
      });
      box.addEventListener("click", function (e) { e.stopPropagation(); });
      box.addEventListener("keydown", function (e) { e.stopPropagation(); }); // + and - type here, not switch the Vision Chip
      label.appendChild(box);
      line.appendChild(el("span", "", names[scout]));
      line.appendChild(label);
      card.appendChild(img);
      card.appendChild(wait);
      card.appendChild(line);
      card.addEventListener("click", function () { pick(n); });
      byId("cams").appendChild(card);
      cards[scout] = card;
      function state() { // the picture, or the placeholder and why
        fetch("/api-sdk/gopod_scout_cam_state?scout=" + encodeURIComponent(scout), { cache: "no-store" })
          .then(function (r) { return r.json(); })
          .then(function (res) {
            if (broken) { broken = false; img.src = feed(scout, box.value); } // its stream ended: asked again
            card.classList.toggle("is-waiting", !res.live);
            why.textContent = res.status || "";
          })
          .catch(function () { card.classList.add("is-waiting"); why.textContent = t("no_answer"); })
          .then(function () { setTimeout(state, stateEvery); });
      }
      state();
    });
    pick(0);
    document.addEventListener("keydown", function (e) {
      if (e.code === "NumpadAdd" || e.key === "+") { e.preventDefault(); pick(selected + 1); }
      if (e.code === "NumpadSubtract" || e.key === "-") { e.preventDefault(); pick(selected - 1); }
    });
    var every = Math.max(0.2, Number(cams.tpu_every_seconds) || 1.2) * 1000;
    function look() {
      if (!scouts.length) return;
      var scout = scouts[selected];
      fetch("/api-sdk/gopod_scout_tpu?scout=" + encodeURIComponent(scout), { cache: "no-store" })
        .then(function (r) { return r.json(); })
        .then(function (res) {
          if (scout !== scouts[selected]) return; // picked another meanwhile
          if (res.frame) byId("chip-frame").src = res.frame;
          byId("chip-objects").textContent = res.live ? (res.objects && res.objects.length ? res.objects.join(", ") : t("nothing")) : "-";
          byId("chip-updated").textContent = res.at || "-";
          byId("chip-status").textContent = res.status || "";
        })
        .catch(function () { byId("chip-status").textContent = t("no_answer"); })
        .then(function () { setTimeout(look, every); });
    }
    look();
  }
  fetch("/api-sdk/gopod_scout_cams", { cache: "no-store" })
    .then(function (r) { return r.json(); })
    .then(start)
    .catch(function () { byId("cams").textContent = "Wire-Pod didn't answer."; }); // no card words without Wire-Pod
})();
