import { askQuestion, createRoom, getHealth, getRoom, joinRoom, upvoteQuestion } from "./api.js";
import { santaGestures, santaWaves, setUpMute, unlockSantaSound } from "./santa.js";

const pollIntervalMillis = 1000;
const roomRoute = /^#\/rooms\/([A-Za-z0-9]+)$/;

const byTestId = (id) => document.querySelector(`[data-testid="${id}"]`);
const tokenKey = (roomCode) => `token:${roomCode}`;

let polling = { refresh: async () => {}, stop: () => {} };
let questionItems = new Map();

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

function newQuestionItem(questionId) {
  const item = document.createElement("li");
  item.dataset.testid = "question";
  item.dataset.questionId = questionId;
  const text = document.createElement("span");
  text.className = "question-text";
  text.dataset.testid = "question-text";
  const upvotes = document.createElement("span");
  upvotes.dataset.testid = "question-upvotes";
  const upvote = document.createElement("button");
  upvote.type = "button";
  upvote.dataset.testid = "upvote";
  upvote.textContent = "Upvote";
  item.append(text, upvotes, upvote);
  return item;
}

// questionItem reuses the question's element, so a redraw never replaces a
// button that is being clicked or is disabled while its upvote runs.
function questionItem(question) {
  const item = questionItems.get(question.id) ?? newQuestionItem(question.id);
  item.querySelector('[data-testid="question-text"]').textContent = question.text;
  item.querySelector('[data-testid="question-upvotes"]').textContent = String(question.upvotes);
  item.querySelector('[data-testid="upvote"]').setAttribute("aria-label", `Upvote: ${question.text}`);
  return item;
}

function placeInOrder(list, items) {
  items.forEach((item, i) => {
    if (list.children[i] !== item) list.insertBefore(item, list.children[i] ?? null);
  });
  while (list.children.length > items.length) list.lastElementChild.remove();
}

function drawRoom(room) {
  byTestId("room-code").textContent = room.roomCode;
  byTestId("participant-count").textContent = String(room.participants);
  const items = room.questions.map(questionItem);
  questionItems = new Map(room.questions.map((question, i) => [question.id, items[i]]));
  placeInOrder(byTestId("question-list"), items);
  byTestId("empty-list").hidden = room.questions.length > 0;
  drawTilt(room.tilting);
}

// drawTilt shows the server's tilt flag; style.css animates the list from it.
function drawTilt(tilting) {
  byTestId("question-list").dataset.tilting = String(tilting);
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
  questionItems = new Map();
  byTestId("question-list").replaceChildren(loading);
  delete byTestId("question-list").dataset.tilting;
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
  santaGestures();
  input.value = "";
  showError("");
  await polling.refresh();
}

async function upvote(questionId) {
  const { roomCode, token } = currentRoom();
  await upvoteQuestion(roomCode, token, questionId);
  santaWaves();
  showError("");
  await polling.refresh();
}

byTestId("question-list").addEventListener("click", (event) => {
  const button = event.target.closest('[data-testid="upvote"]');
  if (!button) return;
  whileDisabled(button, () => upvote(button.closest('[data-testid="question"]').dataset.questionId));
});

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
  unlockSantaSound();
  whileDisabled(byTestId("ask-question"), ask);
});

byTestId("question-input").addEventListener("keydown", (event) => {
  if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
    event.preventDefault();
    document.getElementById("ask-form").requestSubmit();
  }
});

window.addEventListener("hashchange", route);
setUpMute();
route();
showServiceStatus();
