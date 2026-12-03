import { createRoom, getHealth, getRoom, joinRoom } from "./api.js";

const pollIntervalMillis = 1000;
const roomRoute = /^#\/rooms\/([A-Za-z0-9]+)$/;

const byTestId = (id) => document.querySelector(`[data-testid="${id}"]`);
const tokenKey = (roomCode) => `token:${roomCode}`;

let stopPolling = () => {};

function showError(message) {
  byTestId("error").textContent = message;
  byTestId("error").hidden = !message;
}

async function showServiceStatus() {
  try {
    const { status } = await getHealth();
    byTestId("service-status").textContent = status;
  } catch (error) {
    byTestId("service-status").textContent = "unavailable";
    showError(error.message);
  }
}

function showScreen(name) {
  document.getElementById("start-screen").hidden = name !== "start";
  document.getElementById("room-screen").hidden = name !== "room";
}

async function whileDisabled(button, action) {
  button.disabled = true;
  try {
    await action();
  } catch (error) {
    showError(error.message);
  } finally {
    button.disabled = false;
  }
}

function enterRoom({ roomCode, participantToken }) {
  sessionStorage.setItem(tokenKey(roomCode), participantToken);
  showError("");
  location.hash = `#/rooms/${roomCode}`;
}

function drawRoom(room) {
  byTestId("room-code").textContent = room.roomCode;
  byTestId("participant-count").textContent = String(room.participants);
}

function pollRoom(roomCode, token) {
  let active = true;
  const refresh = async () => {
    try {
      const room = await getRoom(roomCode, token);
      if (active) drawRoom(room);
    } catch (error) {
      if (active) showError(error.message);
    }
  };
  refresh();
  const timer = setInterval(refresh, pollIntervalMillis);
  return () => {
    active = false;
    clearInterval(timer);
  };
}

function route() {
  stopPolling();
  stopPolling = () => {};
  const match = location.hash.match(roomRoute);
  const roomCode = match ? match[1].toUpperCase() : "";
  const token = roomCode && sessionStorage.getItem(tokenKey(roomCode));
  if (!token) {
    byTestId("room-code-input").value = roomCode;
    showScreen("start");
    return;
  }
  byTestId("room-code").textContent = roomCode;
  showScreen("room");
  stopPolling = pollRoom(roomCode, token);
}

byTestId("create-room").addEventListener("click", (event) =>
  whileDisabled(event.currentTarget, async () => enterRoom(await createRoom())),
);

document.getElementById("join-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const roomCode = byTestId("room-code-input").value.trim().toUpperCase();
  whileDisabled(byTestId("join-room"), async () => enterRoom(await joinRoom(roomCode)));
});

window.addEventListener("hashchange", route);
route();
showServiceStatus();
