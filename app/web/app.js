import { askQuestion, createRoom, getHealth, getRoom, joinRoom } from "./api.js";

const pollIntervalMillis = 1000;
const roomRoute = /^#\/rooms\/([A-Za-z0-9]+)$/;

const byTestId = (id) => document.querySelector(`[data-testid="${id}"]`);
const tokenKey = (roomCode) => `token:${roomCode}`;

let polling = { refresh: async () => {}, stop: () => {} };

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

function questionItem(question) {
  const item = document.createElement("li");
  item.dataset.testid = "question";
  const text = document.createElement("span");
  text.className = "question-text";
  text.dataset.testid = "question-text";
  text.textContent = question.text;
  const upvotes = document.createElement("span");
  upvotes.dataset.testid = "question-upvotes";
  upvotes.textContent = String(question.upvotes);
  item.append(text, upvotes);
  return item;
}

function drawRoom(room) {
  byTestId("room-code").textContent = room.roomCode;
  byTestId("participant-count").textContent = String(room.participants);
  byTestId("question-list").replaceChildren(...room.questions.map(questionItem));
  byTestId("empty-list").hidden = room.questions.length > 0;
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
  return {
    refresh,
    stop: () => {
      active = false;
      clearInterval(timer);
    },
  };
}

function showLoading() {
  const loading = document.createElement("li");
  loading.textContent = "Loading questions…";
  byTestId("question-list").replaceChildren(loading);
  byTestId("empty-list").hidden = true;
}

function currentRoom() {
  const match = location.hash.match(roomRoute);
  const roomCode = match ? match[1].toUpperCase() : "";
  return { roomCode, token: roomCode && sessionStorage.getItem(tokenKey(roomCode)) };
}

function route() {
  polling.stop();
  polling = { refresh: async () => {}, stop: () => {} };
  const { roomCode, token } = currentRoom();
  if (!token) {
    byTestId("room-code-input").value = roomCode;
    showScreen("start");
    return;
  }
  byTestId("room-code").textContent = roomCode;
  showLoading();
  showScreen("room");
  polling = pollRoom(roomCode, token);
}

// ask sends the text as typed: the server trims it and checks its length.
async function ask() {
  const { roomCode, token } = currentRoom();
  const input = byTestId("question-input");
  await askQuestion(roomCode, token, input.value);
  input.value = "";
  showError("");
  await polling.refresh();
}

byTestId("create-room").addEventListener("click", (event) =>
  whileDisabled(event.currentTarget, async () => enterRoom(await createRoom())),
);

document.getElementById("join-form").addEventListener("submit", (event) => {
  event.preventDefault();
  const roomCode = byTestId("room-code-input").value.trim().toUpperCase();
  whileDisabled(byTestId("join-room"), async () => enterRoom(await joinRoom(roomCode)));
});

document.getElementById("ask-form").addEventListener("submit", (event) => {
  event.preventDefault();
  whileDisabled(byTestId("ask-question"), ask);
});

byTestId("question-input").addEventListener("keydown", (event) => {
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
    event.preventDefault();
    document.getElementById("ask-form").requestSubmit();
  }
});

window.addEventListener("hashchange", route);
route();
showServiceStatus();
