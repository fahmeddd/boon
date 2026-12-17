// boon. front end: draws reports on the map and sends new ones to the server.
//
// How the pieces talk:
//   browser  --GET  /api/reports-->  Go server  --SQL-->  boon.db
//   browser  --POST /api/reports-->  Go server  --SQL-->  boon.db
// In 2019 this file (then input-handling.js) was empty, so the form never
// reached the server and the map never showed any pins.
(function () {
  'use strict';

  const RESOURCES = [
    { key: 'food', label: 'Food', img: 'img/food.png' },
    { key: 'water', label: 'Water', img: 'img/water.png' },
    { key: 'shelter', label: 'Shelter', img: 'img/shelter.png' },
    { key: 'firstAid', label: 'First aid', img: 'img/first_aid.png' },
  ];
  const COLORS = { ok: '#4ade80', mixed: '#fbbf24', need: '#f87171', none: '#9aa5b5' };
  const REFRESH_MS = 30000;
  const DEFAULT_VIEW = { center: [28.6024, -81.2001], zoom: 13 }; // UCF, home of Knight Hacks

  // ---- Talking to the server ------------------------------------------
  const api = {
    async list() {
      const res = await fetch('/api/reports');
      if (!res.ok) throw new Error(await res.text());
      return res.json();
    },
    async add(report) {
      const res = await fetch('/api/reports', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(report),
      });
      if (!res.ok) throw new Error((await res.text()) || 'Could not save');
      return res.json();
    },
  };

  // ---- Map ---------------------------------------------------------------
  const map = L.map('map', { zoomControl: true }).setView(DEFAULT_VIEW.center, DEFAULT_VIEW.zoom);
  // Free OpenStreetMap tiles, no API key. CSS (.leaflet-tile-pane in
  // style.css) inverts them into a dark map like the 2019 Google style.
  L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
    maxZoom: 19,
    attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
  }).addTo(map);

  const pins = L.layerGroup().addTo(map);
  const shown = new Set(); // report ids already on the map

  // Centre on the visitor if they allow it (same idea as the 2019 map.js).
  if (navigator.geolocation) {
    navigator.geolocation.getCurrentPosition(
      (p) => map.setView([p.coords.latitude, p.coords.longitude], 14),
      () => {}, // denied or failed: keep the default view
      { timeout: 8000 }
    );
  }

  // Green if everything reported is available, red if everything is short,
  // amber for a mix.
  function overall(r) {
    const vals = RESOURCES.map((x) => r[x.key]).filter(Boolean);
    if (!vals.length) return 'none';
    const short = vals.filter((v) => v === 'unavailable').length;
    if (short === 0) return 'ok';
    if (short === vals.length) return 'need';
    return 'mixed';
  }

  function escapeHTML(s) {
    return String(s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }

  function timeAgo(iso) {
    const s = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000);
    if (s < 60) return 'just now';
    if (s < 3600) return Math.round(s / 60) + ' min ago';
    if (s < 86400) return Math.round(s / 3600) + ' h ago';
    return Math.round(s / 86400) + ' d ago';
  }

  function popupHTML(r) {
    const rows = RESOURCES.map((x) => {
      const v = r[x.key] || 'unknown';
      const text = v === 'unknown' ? 'not reported' : v;
      return `<div class="pop-row"><img src="${x.img}" alt="">${x.label}<span class="st ${v}">${text}</span></div>`;
    }).join('');
    const note = r.note ? `<p class="pop-note">${escapeHTML(r.note)}</p>` : '';
    const who = r.author ? escapeHTML(r.author) : 'Anonymous';
    return `${rows}${note}<div class="pop-meta">${who} · ${timeAgo(r.createdAt)}</div>`;
  }

  function addPin(r) {
    if (shown.has(r.id)) return;
    shown.add(r.id);
    L.circleMarker([r.lat, r.lon], {
      radius: 9, weight: 2, color: '#000', fillColor: COLORS[overall(r)], fillOpacity: 0.9,
    }).bindPopup(() => popupHTML(r)).addTo(pins);
  }

  async function refresh() {
    try {
      (await api.list()).forEach(addPin);
    } catch (e) {
      console.error(e);
      toast('Could not load reports. Is the server running?');
    }
  }

  // ---- Report panel ------------------------------------------------------
  const panel = document.getElementById('panel');
  const form = document.getElementById('report-form');
  const errorEl = document.getElementById('form-error');
  const submitBtn = document.getElementById('submit-btn');
  let draftPin = null; // the draggable marker showing where the report goes

  const pinIcon = L.divIcon({
    className: '',
    html: '<svg width="28" height="40" viewBox="0 0 28 40"><path d="M14 0C6.3 0 0 6.3 0 14c0 10.5 14 26 14 26s14-15.5 14-26C28 6.3 21.7 0 14 0z" fill="#7fff00" stroke="#000" stroke-width="2"/><circle cx="14" cy="14" r="5" fill="#000"/></svg>',
    iconSize: [28, 40],
    iconAnchor: [14, 40],
  });

  function placeDraft(latlng) {
    if (draftPin) draftPin.setLatLng(latlng);
    else draftPin = L.marker(latlng, { draggable: true, icon: pinIcon, keyboard: false }).addTo(map);
  }

  function openPanel() {
    panel.hidden = false;
    errorEl.textContent = '';
    placeDraft(map.getCenter());
  }

  function closePanel() {
    panel.hidden = true;
    if (draftPin) { map.removeLayer(draftPin); draftPin = null; }
  }

  document.getElementById('report-btn').addEventListener('click', openPanel);
  document.getElementById('panel-close').addEventListener('click', closePanel);
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && !panel.hidden) closePanel(); });

  // Tapping the map moves the pin while the panel is open.
  map.on('click', (e) => { if (!panel.hidden) placeDraft(e.latlng); });

  document.getElementById('locate-btn').addEventListener('click', () => {
    if (!navigator.geolocation) return toast('Your browser cannot share its location.');
    navigator.geolocation.getCurrentPosition(
      (p) => {
        const ll = [p.coords.latitude, p.coords.longitude];
        placeDraft(ll);
        map.setView(ll, 16);
      },
      () => toast('Location blocked. Drag the pin instead.'),
      { enableHighAccuracy: true, timeout: 10000 }
    );
  });

  // Radio buttons can't normally be un-ticked; allow it so "don't know" is possible.
  form.querySelectorAll('input[type=radio]').forEach((input) => {
    input.addEventListener('mousedown', () => { input.dataset.was = input.checked ? '1' : ''; });
    input.addEventListener('click', () => { if (input.dataset.was) { input.checked = false; input.dataset.was = ''; } });
  });

  form.addEventListener('submit', async (e) => {
    e.preventDefault(); // stop the browser's old-style page reload
    errorEl.textContent = '';
    const data = new FormData(form);
    const ll = draftPin.getLatLng();
    const report = {
      lat: Number(ll.lat.toFixed(6)),
      lon: Number(ll.lng.toFixed(6)),
      note: (data.get('note') || '').trim(),
      author: (data.get('author') || '').trim(),
    };
    RESOURCES.forEach((x) => { report[x.key] = data.get(x.key) || ''; });

    if (!RESOURCES.some((x) => report[x.key])) {
      errorEl.textContent = 'Mark at least one resource as available or unavailable.';
      return;
    }

    submitBtn.disabled = true;
    try {
      const saved = await api.add(report);
      addPin(saved);
      form.reset();
      closePanel();
      toast('Thanks. Your report is on the map.');
    } catch (err) {
      errorEl.textContent = err.message;
    } finally {
      submitBtn.disabled = false;
    }
  });

  // ---- Misc --------------------------------------------------------------
  const aboutDlg = document.getElementById('about');
  document.getElementById('about-btn').addEventListener('click', () => aboutDlg.showModal());

  let toastTimer;
  function toast(msg) {
    const el = document.getElementById('toast');
    el.textContent = msg;
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('show'), 3500);
  }

  refresh();
  setInterval(refresh, REFRESH_MS);
})();
