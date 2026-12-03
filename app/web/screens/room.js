import {
  closeRoom,
  getRoom,
  getRoomQrCode,
  markQuestionAnswered,
  postQuestion,
  reactToQuestion,
  removeReaction,
  takeBackVote,
  upvoteQuestion,
  watchRoom,
} from "../api.js";
import { byTestId, clearError, rememberFocus, showError } from "../dom.js";
import { roomAddress } from "../routes.js";
import { createAnswering } from "./answering.js";
import { createCloseRoom } from "./close-room.js";
import { createLive } from "./live.js";
import { createConfirmations } from "./confirmations.js";
import { createPostForm } from "./post-form.js";
import { createQrPanel } from "./qr-panel.js";
import { createQuestionList } from "./question-list.js";
import { createReload } from "./reload.js";
import { createResults } from "./results.js";
import { createToggle } from "./toggles.js";

const ROOM_CODE_TEXT = /^[A-Za-z0-9]+$/;
const EMPTY_FOR_PARTICIPANT = "No questions yet. Ask the first one.";
const EMPTY_FOR_PRESENTER = "No questions yet. Share the QR code or the room code.";
const EMPTY_WHEN_CLOSED = "No questions were asked in this room.";

function showState(visible) {
  const states = {
    loading: byTestId("room-loading"),
    failed: document.getElementById("room-failed"),
    notFound: byTestId("room-not-found"),
    loaded: document.getElementById("room-content"),
  };
  for (const [name, element] of Object.entries(states)) {
    element.hidden = name !== visible;
  }
}

function emptyText(room, isPresenter) {
  if (room.closed) return EMPTY_WHEN_CLOSED;
  return isPresenter ? EMPTY_FOR_PRESENTER : EMPTY_FOR_PARTICIPANT;
}

const questionIn = (room, id) => room.questions.find((question) => question.id === id);

// The presenter's view links to what the audience sees. The participant view
// links back, but only in a browser that has the room's key.
function showViewLinks(code, isPresenter, hasKey) {
  const toParticipant = byTestId("participant-view-link");
  toParticipant.href = roomAddress(code, false);
  toParticipant.hidden = !isPresenter;
  const toPresenter = byTestId("presenter-view-link");
  toPresenter.href = roomAddress(code, true);
  toPresenter.hidden = isPresenter || !hasKey;
}

function render(room, isPresenter) {
  byTestId("room-code").textContent = room.code;
  byTestId("presenter-notice").hidden = !isPresenter;
  byTestId("closed-notice").hidden = !room.closed;
  byTestId("empty-state").textContent = emptyText(room, isPresenter);
  byTestId("empty-state").hidden = room.questions.length > 0;
  showState("loaded");
}

export function createRoom(context) {
  const { device } = context;
  let requestedCode = "";
  // Whether the address asks for the presenter view.
  let presenting = false;
  let shownRoom = null;

  const fetchRoom = () => getRoom(requestedCode, device.browserId());
  const live = createLive({
    open: (handlers) => watchRoom(requestedCode, device.browserId(), handlers),
    load: fetchRoom,
    show: showRoom,
    gone: showFailure,
    onMessage: () => reload.messageArrived(),
  });
  const reload = createReload({ context, load: fetchRoom, show: showRoom, gone: showFailure, live });
  const results = createResults({ isLive: live.isLive, shownRoom: () => shownRoom, reload: reload.start });
  const postForm = createPostForm({
    context,
    send: (text) => postQuestion(requestedCode, text),
    reload: reload.start,
    // On a live page the socket brings the new question.
    showPosted: () => {
      if (!live.isLive()) reload.start();
    },
  });

  const confirmations = createConfirmations();
  const presenterAction = { context, reload: reload.start, shown: results.shown, keyRefused };
  const presenterKey = () => device.presenterKey(requestedCode);
  const closing = createCloseRoom({
    confirmations,
    action: {
      ...presenterAction,
      send: () => closeRoom(requestedCode, presenterKey()),
      hasResult: (room) => room.closed,
    },
  });
  const createAnswerRow = createAnswering({
    confirmations,
    send: (id) => markQuestionAnswered(requestedCode, id, presenterKey()),
    action: presenterAction,
  });

  const qrPanel = createQrPanel({ imageUrl: getRoomQrCode });

  const toggle = createToggle({
    context,
    reload: reload.start,
    shown: results.shown,
    setBusy: (button, busy) => questions.setBusy(button, busy),
  });

  function toggleVote(question, button) {
    const call = question.voted ? takeBackVote : upvoteQuestion;
    toggle(button, {
      wanted: !question.voted,
      send: () => call(requestedCode, question.id, device.browserId()),
      stateIn: (room) => questionIn(room, question.id)?.voted,
    });
  }

  function toggleReaction(question, { emoji, reacted }, button) {
    const call = reacted ? removeReaction : reactToQuestion;
    toggle(button, {
      wanted: !reacted,
      send: () => call(requestedCode, question.id, emoji, device.browserId()),
      stateIn: (room) => questionIn(room, question.id)?.reactions.find((each) => each.emoji === emoji).reacted,
    });
  }

  const questions = createQuestionList({
    list: byTestId("question-list"),
    onVote: toggleVote,
    onReaction: toggleReaction,
    createAnswerRow,
  });

  function showRoom(room) {
    const losesFocus = room.closed && (closing.holdsFocus() || postForm.holdsFocus() || questions.holdsToggleFocus());
    const hasKey = device.presenterKey(room.code) !== null;
    if (presenting && !hasKey) leavePresenterAddress(room.code);
    const isPresenter = presenting;
    shownRoom = room;
    render(room, isPresenter);
    showViewLinks(room.code, isPresenter, hasKey);
    // After render: only a shown list can take the focus back.
    questions.update(room, isPresenter);
    postForm.showFor({ isPresenter, closed: room.closed });
    closing.showFor({ available: isPresenter && !room.closed });
    qrPanel.showFor(room, isPresenter);
    if (losesFocus) byTestId("closed-notice").focus();
    results.roomShown(room);
  }

  // This browser cannot present the room: it shows the participant view at the
  // room's own address, so that a copied address does not lead here again. The
  // explanation stays for this visit.
  function leavePresenterAddress(code) {
    presenting = false;
    history.replaceState(null, "", roomAddress(code, false));
    byTestId("presenter-lost").hidden = false;
  }

  // The stored key is useless, so this browser becomes a participant's.
  function keyRefused() {
    const losesFocus = closing.holdsFocus() || questions.holdsPresenterFocus();
    device.forgetPresenterKey(requestedCode);
    showRoom(shownRoom);
    if (losesFocus) byTestId("presenter-lost").focus();
  }

  async function load() {
    const isCurrent = context.watchVisit();
    const restoreRetryFocus = rememberFocus(byTestId("retry-button"));
    showState("loading");
    try {
      const room = await fetchRoom();
      if (!isCurrent()) return;
      clearError();
      history.replaceState(null, "", roomAddress(room.code, presenting));
      requestedCode = room.code;
      showRoom(room);
      live.start();
    } catch (error) {
      if (!isCurrent()) return;
      showFailure(error);
      restoreRetryFocus();
    }
  }

  function showFailure(error) {
    if (error.status === 404) {
      live.stop();
      reload.end();
      results.end();
      device.forgetPresenterKey(requestedCode.toUpperCase());
      clearError();
      showState("notFound");
      postForm.roomGone();
      return;
    }
    showError(error.message);
    showState("failed");
  }

  byTestId("retry-button").addEventListener("click", load);
  byTestId("back-home-button").addEventListener("click", context.goHomeToJoin);

  return {
    // Forgets everything that belongs to the room shown before.
    leave() {
      live.stop();
      results.cancel();
      reload.cancel();
      postForm.reset();
      closing.reset();
      byTestId("presenter-lost").hidden = true;
      questions.clear();
      qrPanel.reset();
    },
    // route is what parseRoomAddress gives.
    show(route) {
      const { code, known } = route;
      requestedCode = code;
      presenting = route.presenting;
      // The contract answers any other text like an unknown code, and some of
      // it, such as a slash, would not reach getRoom's path.
      if (known && ROOM_CODE_TEXT.test(code)) load();
      else showState("notFound");
    },
  };
}
