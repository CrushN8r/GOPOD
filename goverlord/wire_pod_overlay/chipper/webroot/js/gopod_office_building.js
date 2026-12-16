// goverlord/wire_pod_overlay/chipper/webroot/js/gopod_office_building.js
// The GOPOD office buildings: the skyline (no ?b=) or one building (?b=<slug>), built from
// gopod_office_building.json (the cards, live) and the chat page's persona_colours.
(function () {
  "use strict";

  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }
  function fill(s, vars) {
    return String(s || "").replace(/\{(\w+)\}/g, function (m, k) { return vars[k] !== undefined ? vars[k] : m; });
  }

  function skylineAndRain() {
    var sky = document.querySelector(".skyline");
    for (var i = 0; i < 34; i++) {
      var b = el("div", "sky");
      b.style.height = (25 + Math.random() * 75) + "%";
      for (var j = 0; j < 14; j++) {
        var w = el("i", Math.random() < 0.25 ? "p" : "");
        w.style.left = (10 + Math.random() * 75) + "%";
        w.style.top = (Math.random() * 90) + "%";
        b.appendChild(w);
      }
      sky.appendChild(b);
    }
    var c = document.getElementById("rain"), x = c.getContext("2d"), drops = [];
    function size() { c.width = innerWidth; c.height = innerHeight; }
    size();
    addEventListener("resize", size);
    for (var k = 0; k < 260; k++) drops.push({ x: Math.random() * innerWidth, y: Math.random() * innerHeight, l: 8 + Math.random() * 16, v: 6 + Math.random() * 8 });
    (function fall() {
      x.clearRect(0, 0, c.width, c.height);
      x.strokeStyle = "rgba(170,190,255,.35)";
      x.lineWidth = 1;
      x.beginPath();
      drops.forEach(function (d) {
        x.moveTo(d.x, d.y); x.lineTo(d.x - 2, d.y + d.l);
        d.y += d.v; d.x -= 0.6;
        if (d.y > c.height) { d.y = -20; d.x = Math.random() * c.width; }
      });
      x.stroke();
      requestAnimationFrame(fall);
    })();
  }

  function room(r, colours) {
    var d = el("div", "room"), col = r.persona && colours[r.persona];
    if (col) {
      d.style.background = col.background || "";
      d.style.borderColor = col.border || "";
      if (col.text) d.style.color = col.text;
    }
    d.appendChild(el("b", "", r.title));
    d.appendChild(el("span", "", r.head));
    d.appendChild(el("small", "", r.path));
    return d;
  }

  function basement(label, mission, width) {
    var b = el("div", "base");
    b.style.width = width + "%";
    b.appendChild(el("div", "lbl", label));
    (mission || []).forEach(function (m) { b.appendChild(el("p", "", m)); });
    return b;
  }

  function nav(data) {
    var n = el("div", "nav"), a = el("a", "", data.skyline);
    a.href = "gopod_office_building.html";
    n.appendChild(a);
    data.buildings.forEach(function (b) {
      var l = el("a", "", b.name);
      l.href = "gopod_office_building.html?b=" + encodeURIComponent(b.slug);
      n.appendChild(l);
    });
    return n;
  }

  function count(b) {
    var n = b.penthouse.length;
    b.floors.forEach(function (f) { n += f.length; });
    return n;
  }

  function city(street, data) {
    street.appendChild(el("div", "sign", data.title));
    street.appendChild(el("div", "tag", data.tag));
    var c = el("div", "city");
    data.buildings.forEach(function (b) {
      var a = el("a", "bld"), rooms = count(b), win = el("div", "win");
      a.href = "gopod_office_building.html?b=" + encodeURIComponent(b.slug);
      a.appendChild(el("b", "", b.name));
      for (var i = 0; i < Math.min(40, rooms); i++) win.appendChild(el("i", (i * 7 + rooms) % 5 === 0 ? "o" : ""));
      a.appendChild(win);
      a.appendChild(el("span", "", rooms + " rooms · " + b.floors.length + " floors"));
      c.appendChild(a);
    });
    street.appendChild(c);
    var base = basement(data.city_basement, data.mission, 60);
    base.style.marginTop = "30px";
    street.appendChild(base);
  }

  function building(street, data, b, colours) {
    street.appendChild(el("div", "sign", b.name));
    street.appendChild(el("div", "tag", data.tower_tag));
    var tower = el("div", "tower"), width = 46;
    var pent = el("div", "floor pent"), pr = el("div", "rooms");
    pent.style.width = width + "%";
    pent.appendChild(el("span", "lamp"));
    pent.appendChild(el("div", "lbl", data.penthouse));
    if (b.penthouse.length) b.penthouse.forEach(function (r) { pr.appendChild(room(r, colours)); });
    else pr.appendChild(el("div", "more", data.no_readme));
    pent.appendChild(pr);
    tower.appendChild(pent);
    var most = data.max_rooms || 14;
    b.floors.forEach(function (rooms, i) {
      width = Math.min(100, width + 9);
      var f = el("div", "floor"), rs = el("div", "rooms");
      f.style.width = width + "%";
      f.appendChild(el("span", "lamp"));
      f.appendChild(el("div", "lbl", fill(data.floor, { n: i + 1, rooms: rooms.length })));
      rooms.slice(0, most).forEach(function (r) { rs.appendChild(room(r, colours)); });
      if (rooms.length > most) rs.appendChild(el("div", "more", fill(data.more, { n: rooms.length - most })));
      f.appendChild(rs);
      tower.appendChild(f);
    });
    tower.appendChild(basement(data.basement, data.mission, width));
    street.appendChild(tower);
  }

  skylineAndRain();
  Promise.all([
    fetch("gopod_office_building.json", { cache: "no-store" }).then(function (r) { return r.json(); }),
    fetch("gopod_settings_full.json", { cache: "no-store" }).then(function (r) { return r.json(); }).catch(function () { return {}; })
  ]).then(function (got) {
    var data = got[0], colours = (got[1] && got[1].persona_colours) || {};
    var street = document.getElementById("street");
    var slug = new URLSearchParams(location.search).get("b"), pick = null;
    data.buildings.forEach(function (b) { if (b.slug === slug) pick = b; });
    if (pick) building(street, data, pick, colours);
    else city(street, data);
    street.appendChild(nav(data));
  });
})();
