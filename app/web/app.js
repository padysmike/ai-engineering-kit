import { clearError, byTestId } from "./dom.js";
import { parseRoomAddress, roomAddress } from "./routes.js";
import { createHome } from "./screens/home.js";
import { createRoom } from "./screens/room.js";

const BROWSER_ID_KEY = "browserId";
const presenterKeyName = (code) => `presenterKey:${code}`;

function randomUuid() {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
  return hex.replace(/^(.{8})(.{4})(.{4})(.{4})/, "$1-$2-$3-$4-");
}

const device = {
  browserId() {
    let id = localStorage.getItem(BROWSER_ID_KEY);
    if (!id) {
      id = randomUuid();
      localStorage.setItem(BROWSER_ID_KEY, id);
    }
    return id;
  },
  presenterKey: (code) => localStorage.getItem(presenterKeyName(code)),
  keepPresenterKey: (code, key) => localStorage.setItem(presenterKeyName(code), key),
  forgetPresenterKey: (code) => localStorage.removeItem(presenterKeyName(code)),
};

let visit = 0;
let focusCodeOnHome = false;

const context = {
  device,
  // Tells a screen whether the person is still where its request started.
  watchVisit() {
    const started = visit;
    return () => started === visit;
  },
  goToRoom(code, { presenting = false } = {}) {
    location.hash = roomAddress(code, presenting);
  },
  goHomeToJoin() {
    focusCodeOnHome = true;
    location.hash = "#/";
  },
};

const home = createHome(context);
const room = createRoom(context);

function showRoute() {
  visit += 1;
  clearError();
  room.leave();
  const route = parseRoomAddress(location.hash);
  byTestId("code-input").value = "";
  document.getElementById("home-screen").hidden = Boolean(route);
  document.getElementById("room-screen").hidden = !route;
  if (route) {
    room.show(route);
    return;
  }
  home.show({ focusCode: focusCodeOnHome });
  focusCodeOnHome = false;
}

byTestId("error-dismiss").addEventListener("click", clearError);
window.addEventListener("hashchange", showRoute);
showRoute();
