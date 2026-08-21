// Seismic-network console: builds a network + stations + velocity model,
// registers an event with arrivals, locates it, computes magnitudes + a quick
// report, solves the focal mechanism, runs reconcile (restart recovery) and
// builds an event summary — exercising the same business read/write paths the
// smoke test asserts.

const $ = (id) => document.getElementById(id);

async function api(method, path, body) {
  const opt = { method, headers: {} };
  if (body !== undefined) {
    opt.headers["Content-Type"] = "application/json";
    opt.body = JSON.stringify(body);
  }
  const r = await fetch(path, opt);
  let data = null;
  const txt = await r.text();
  if (txt) { try { data = JSON.parse(txt); } catch { data = txt; } }
  return { ok: r.ok, status: r.status, data };
}

function show(id, obj) {
  $(id).textContent = typeof obj === "string" ? obj : JSON.stringify(obj, null, 2);
}

// Parse the layer list "d,vp,vs|d,vp,vs".
function parseLayers(s) {
  return s.split("|").map((seg) => {
    const [d, vp, vs] = seg.split(",").map(Number);
    return { top_depth_km: d, vp, vs };
  });
}

// Synthetic arrivals around a point source, used by the "载入示例到时" button.
function syntheticArrivals(originISO, lat, lon, depth, stations) {
  // Crude but representative: P arrives ~depth/Vp + dist/Vp; here we just
  // offset by a per-station delay so the API round-trips real data.
  const base = new Date(originISO).getTime();
  return stations.map((s, i) => {
    const dist = Math.hypot((s.lat - lat) * 111, (s.lon - lon) * 111);
    const pDelay = depth / 6.0 + dist / 6.0;
    const sDelay = depth / 3.5 + dist / 3.5;
    return [
      { station_code: s.code, phase: "P", arrival_time: new Date(base + pDelay * 1000).toISOString(), first_motion: i % 2 === 0 ? "up" : "down", amplitude_mm: 0.5 + i * 0.1, period_s: 0.5 },
      { station_code: s.code, phase: "S", arrival_time: new Date(base + sDelay * 1000).toISOString(), first_motion: "none", amplitude_mm: 0.8 + i * 0.1, period_s: 0.8 },
    ];
  }).flat();
}

let cachedStations = [];

async function refreshStations() {
  const r = await api("GET", "/api/stations");
  if (r.ok && Array.isArray(r.data)) cachedStations = r.data;
}

window.addEventListener("DOMContentLoaded", async () => {
  const h = await api("GET", "/api/health");
  $("health").textContent = "服务状态：" + (h.ok ? "ok " + (h.data && h.data.version) : "down");

  $("btn-net").onclick = async () => {
    const r = await api("POST", "/api/networks", { code: $("net-code").value, name: $("net-name").value });
    show("net-out", r);
  };
  $("btn-station").onclick = async () => {
    const st = {
      network_id: +$("st-net").value, code: $("st-code").value,
      lat: +$("st-lat").value, lon: +$("st-lon").value, elevation_m: +$("st-elev").value,
      type: $("st-type").value, sensitivity: +$("st-sens").value, online: true,
    };
    const r = await api("POST", "/api/stations", st);
    show("net-out", r);
    await refreshStations();
  };
  $("btn-vm").onclick = async () => {
    const r = await api("POST", "/api/velocity-models", { name: $("vm-name").value, layers: parseLayers($("vm-layers").value) });
    show("net-out", r);
  };

  $("btn-event").onclick = async () => {
    const r = await api("POST", "/api/events", {
      origin_time: $("ev-origin").value, lat: +$("ev-lat").value,
      lon: +$("ev-lon").value, depth_km: +$("ev-depth").value,
    });
    show("ev-out", r);
  };
  $("btn-load-template").onclick = async () => {
    await refreshStations();
    const arrivals = syntheticArrivals($("ev-origin").value, +$("ev-lat").value, +$("ev-lon").value, +$("ev-depth").value, cachedStations.length ? cachedStations : [{ code: "S01", lat: 30, lon: 103 }]);
    $("ar-status").textContent = "已载入 " + arrivals.length + " 条到时(待录入)";
    window._arrivals = arrivals;
    show("ev-out", arrivals);
  };
  $("btn-arrivals").onclick = async () => {
    const arrivals = window._arrivals || [];
    const r = await api("POST", "/api/events/" + $("ar-event").value + "/arrivals", { arrivals });
    $("ar-status").textContent = r.ok ? "已录入" : ("失败 " + r.status);
    show("ev-out", r);
  };

  const evId = () => +$("op-event").value;
  $("btn-locate").onclick = async () => { show("op-out", await api("POST", "/api/events/" + evId() + "/locate", {})); };
  $("btn-mag").onclick = async () => { show("op-out", await api("POST", "/api/events/" + evId() + "/magnitude", { fault_area_m2: 1e6, slip_m: 0.2, body_amp_um: 100, surf_amp_um: 50 })); };
  $("btn-qr").onclick = async () => { show("op-out", await api("POST", "/api/events/" + evId() + "/quick-report", {})); };
  $("btn-focal").onclick = async () => { show("op-out", await api("POST", "/api/events/" + evId() + "/focal-mechanism", { fault_area_m2: 1e6, slip_m: 0.2 })); };
  $("btn-revise").onclick = async () => {
    show("op-out", await api("POST", "/api/events/" + evId() + "/quick-report/revise", {
      origin_time: $("ev-origin").value, lat: +$("rv-lat").value, lon: +$("rv-lon").value, depth_km: +$("ev-depth").value, mag: +$("rv-mag").value,
    }));
  };
  $("btn-finalize").onclick = async () => { show("op-out", await api("POST", "/api/events/" + evId() + "/finalize", {})); };

  $("btn-seq").onclick = async () => {
    show("ops-out", await api("POST", "/api/sequences", {
      mainshock_id: +$("seq-main").value, window_days: +$("seq-days").value, radius_km: +$("seq-radius").value, mag_offset: 0.5,
    }));
  };
  $("btn-reconcile").onclick = async () => { show("ops-out", await api("POST", "/api/reconcile", {})); };
  $("btn-alarms").onclick = async () => { show("ops-out", await api("GET", "/api/alarms")); };
  $("btn-summary").onclick = async () => { show("ops-out", await api("GET", "/api/reports/event-summary/" + evId())); };
  $("btn-reset").onclick = async () => { show("ops-out", await api("POST", "/api/admin/reset", {})); };
});
