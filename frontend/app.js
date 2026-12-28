import { Call, Events } from "/wails/runtime.js";

const call = (method, ...args) => Call.ByName(`main.LightingService.${method}`, ...args);
const $ = (id) => document.getElementById(id);
const make = (tag, props) => Object.assign(document.createElement(tag), props);

// Stands in when there is no hardware, so the interface can still be explored.
const demo = {
  id: "", name: "Preview", driver: "none", kind: "Preview", rgb: true, error: "", levels: 0, hardwareZones: 4,
  zones: ["Left", "WASD", "Middle", "Right"],
  effects: ["static", "breathing", "cycle", "wave", "off"],
  settings: { effect: "static", colors: ["#ff3d81", "#7c5cff", "#00d2ff", "#3dffa0"], brightness: 100, speed: 5 },
};
const presets = ["#ff2d55", "#ff7a1a", "#ffd23d", "#3dff7a", "#00d2ff", "#2f6bff", "#7c5cff", "#ff3dd0", "#ffffff"];
const titles = { static: "Static", breathing: "Breathing", cycle: "Colour cycle", wave: "Wave", off: "Off" };
// Key labels with their relative widths.
const rows = [
  "Esc:1.3 F1 F2 F3 F4 F5 F6 F7 F8 F9 F10 F11 F12 Del:1.3",
  "` 1 2 3 4 5 6 7 8 9 0 - = ⌫:2",
  "Tab:1.5 Q W E R T Y U I O P [ ] \\:1.5",
  "Caps:1.8 A S D F G H J K L ; ' Enter:2.2",
  "Shift:2.4 Z X C V B N M , . / Shift:2.6",
  "Ctrl:1.4 Fn ❖ Alt ␣:6 Alt Ctrl ← ↕ →",
];

let devices = [], current = demo, selectedZone = 0;
const started = performance.now();

const keys = rows.flatMap((row) => {
  const line = make("div", { className: "keys" });
  const items = row.split(" ").map((k) => {
    const [label, width = 1] = k.length > 1 ? k.split(":") : [k];
    const el = make("div", { className: "key", textContent: label });
    el.style.flexGrow = width;
    line.append(el);
    return { el, label, width: Number(width) };
  });
  $("keyboard").append(line);
  const total = items.reduce((sum, k) => sum + k.width, 0);
  let x = 0;
  for (const k of items) {
    k.x = (x + k.width / 2) / total; // position from 0 (left) to 1 (right)
    x += k.width;
  }
  return items;
});

// Which zone lights a key.
function zoneOf(key, zones) {
  const wasd = zones.indexOf("WASD");
  if (wasd >= 0 && "WASD".includes(key.label) && key.label.length === 1) return wasd;
  const across = zones.map((_, i) => i).filter((i) => i !== wasd);
  return across[Math.min(across.length - 1, Math.floor(key.x * across.length))];
}

async function load(method, keep) {
  try {
    const snap = await call(method);
    devices = snap.devices ?? [];
    $("autostart").checked = snap.autostart;
    $("notes").replaceChildren(...(snap.notes ?? []).map((n) => make("li", { textContent: n })));
    $("notesCard").hidden = devices.length > 0 && !snap.canSetup && !(snap.notes ?? []).length;
    $("notesTitle").textContent = devices.length ? "Note" : "No controllable keyboard found";
    $("notesHint").hidden = devices.length > 0;
    $("setup").hidden = !snap.canSetup;
    $("device").hidden = devices.length < 2;
    $("device").replaceChildren(...devices.map((d) => new Option(`${d.name} (${d.driver})`, d.id)));
    const chosen = devices.find((d) => d.id === keep) ?? devices[0];
    if (chosen) $("device").value = chosen.id;
    select(chosen ?? demo);
  } catch (err) {
    status(err, true);
  }
}

function select(device) {
  current = device;
  selectedZone = 0;
  const s = current.settings;
  $("subtitle").textContent = current.id ? `${current.name} · ${current.driver}` : "No keyboard connected";
  $("kind").textContent = current.id ? current.kind : "Preview";
  $("detect").hidden = !current.id || (!current.rgb && current.hardwareZones < 2 && s.layout !== "white");
  $("question").hidden = true;
  $("effects").replaceChildren(...current.effects.map((effect) => {
    const button = make("button", { type: "button", role: "radio" });
    button.dataset.effect = effect;
    button.append(make("i"), titles[effect]);
    button.onclick = () => { current.settings.effect = effect; changed(); };
    return button;
  }));
  // Keyboards with only a few brightness levels get a stepped slider.
  $("brightness").step = current.levels ? 100 / current.levels : 1;
  $("brightness").value = s.brightness;
  $("speed").value = s.speed;
  renderColors();
  refresh();
  status(current.error, true);
}

// One picker per zone for zoned keyboards, a single one otherwise.
function renderColors() {
  const count = current.zones.length <= 8 ? current.zones.length : 1;
  const old = current.settings.colors ?? [];
  current.settings.colors = Array.from({ length: count }, (_, i) => old[Math.min(i, old.length - 1)] ?? "#ffffff");
  $("zones").replaceChildren(...current.settings.colors.map((value, i) => {
    const input = make("input", { type: "color", value });
    input.onfocus = input.onclick = () => { selectedZone = i; };
    input.oninput = () => { current.settings.colors[i] = input.value; changed(); };
    const label = make("label");
    label.append(input, count > 1 ? current.zones[i] : "All keys");
    return label;
  }));
}

function refresh() {
  const { effect, brightness, speed } = current.settings;
  for (const b of $("effects").children) b.setAttribute("aria-checked", b.dataset.effect === effect);
  $("brightnessOut").textContent = `${Math.round(brightness)}%`;
  $("speedOut").textContent = speed;
  $("colorCard").hidden = !current.rgb || !["static", "breathing"].includes(effect);
  $("speedRow").hidden = !["breathing", "cycle", "wave"].includes(effect);
  $("stop").hidden = !["breathing", "cycle", "wave"].includes(effect);
}

// Writes are serialised, and only the newest pending state is sent.
let pending = null, busy = false;
async function changed() {
  refresh();
  if (!current.id) return;
  pending = [current.id, structuredClone(current.settings)];
  if (busy) return;
  busy = true;
  while (pending) {
    const args = pending;
    pending = null;
    try {
      await call("Apply", ...args);
      status("Saved");
    } catch (err) {
      status(err, true);
    }
  }
  busy = false;
}

function status(message, isError = false) {
  $("status").textContent = message?.message ?? message ?? "";
  $("status").classList.toggle("error", isError);
}

function draw(now) {
  const { effect, colors, brightness, speed } = current.settings;
  const phase = ((now - started) / 1000) * speed / 20;
  let level = effect === "off" ? 0 : brightness / 100;
  if (effect === "breathing") level *= (1 - Math.cos(2 * Math.PI * phase)) / 2;
  const n = current.zones.length;
  for (const key of keys) {
    const zone = zoneOf(key, current.zones);
    let color = current.rgb ? colors[Math.min(zone, colors.length - 1)] : "#ffffff";
    if (effect === "cycle") color = `hsl(${phase * 360} 100% 62%)`;
    if (effect === "wave") color = `hsl(${(phase + zone / n) * 360} 100% 62%)`;
    key.el.style.setProperty("--glow", color);
    key.el.style.setProperty("--level", level.toFixed(2));
  }
  requestAnimationFrame(draw);
}

$("swatches").replaceChildren(...presets.map((color) => {
  const button = make("button", { type: "button", title: color });
  button.style.background = color;
  button.onclick = () => {
    current.settings.colors[selectedZone] = color;
    $("zones").querySelectorAll("input")[selectedZone].value = color;
    changed();
  };
  return button;
}));
$("device").onchange = (e) => select(devices.find((d) => d.id === e.target.value));
$("brightness").oninput = (e) => { current.settings.brightness = Math.round(e.target.value); changed(); };
$("speed").oninput = (e) => { current.settings.speed = Number(e.target.value); changed(); };
$("setup").onclick = () => call("Setup").catch((err) => status(err, true));
Events.On("devices-changed", () => load("State", current.id));
$("rescan").onclick = () => { status("Scanning…"); load("Scan"); };
$("stop").onclick = () => { current.settings.effect = "static"; changed(); };
$("quit").onclick = () => call("Quit");
$("autostart").onchange = async (e) => {
  try {
    await call("SetAutostart", e.target.checked);
    status(e.target.checked ? "KbdLight will start at login" : "Start at login is off");
  } catch (err) {
    e.target.checked = !e.target.checked;
    status(err, true);
  }
};
$("detect").onclick = async () => {
  try {
    await call("Identify", current.id);
    $("question").hidden = false;
    status("");
  } catch (err) {
    status(err, true);
  }
};
for (const button of $("question").querySelectorAll("button")) {
  button.onclick = async () => {
    const { id, settings } = current;
    const layout = button.dataset.layout;
    try {
      // Applying also removes the test pattern.
      await call("Apply", id, { ...settings, layout: layout || settings.layout });
      await load("State", id);
      if (!layout) status("The driver accepted the colours but the keyboard did not react.", true);
    } catch (err) {
      status(err, true);
    }
  };
}

select(demo);
$("subtitle").textContent = "Looking for your keyboard…";
requestAnimationFrame(draw);
load("State");
