import { getRoom, postQuestion } from "../api.js";
import { byTestId, clearError, rememberFocus, showError } from "../dom.js";
import { createPostForm } from "./post-form.js";
import { questionItem } from "./question.js";
import { createReload } from "./reload.js";

const ROOM_CODE_TEXT = /^[A-Za-z0-9]+$/;
const EMPTY_FOR_PARTICIPANT = "No questions yet. Ask the first one.";
const EMPTY_FOR_PRESENTER = "No questions yet. Share the QR code or the room code.";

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

function render(room, isPresenter) {
  byTestId("room-code").textContent = room.code;
  byTestId("presenter-notice").hidden = !isPresenter;
  byTestId("empty-state").textContent = isPresenter ? EMPTY_FOR_PRESENTER : EMPTY_FOR_PARTICIPANT;
  byTestId("empty-state").hidden = room.questions.length > 0;
  byTestId("question-list").replaceChildren(...room.questions.map(questionItem));
  showState("loaded");
}

export function createRoom(context) {
  const { device } = context;
  let requestedCode = "";

  const fetchRoom = () => getRoom(requestedCode, device.browserId());
  const reload = createReload({ context, load: fetchRoom, show: showRoom, gone: showFailure });
  const postForm = createPostForm({
    context,
    send: (text) => postQuestion(requestedCode, text),
    reload: reload.start,
  });

  function showRoom(room) {
    const isPresenter = device.presenterKey(room.code) !== null;
    render(room, isPresenter);
    postForm.showFor(isPresenter);
  }

  async function load() {
    const isCurrent = context.watchVisit();
    const restoreRetryFocus = rememberFocus(byTestId("retry-button"));
    showState("loading");
    try {
      const room = await fetchRoom();
      if (!isCurrent()) return;
      clearError();
      history.replaceState(null, "", `#/rooms/${room.code}`);
      requestedCode = room.code;
      showRoom(room);
    } catch (error) {
      if (!isCurrent()) return;
      showFailure(error);
      restoreRetryFocus();
    }
  }

  function showFailure(error) {
    if (error.status === 404) {
      device.forgetPresenterKey(requestedCode.toUpperCase());
      clearError();
      showState("notFound");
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
      reload.cancel();
      postForm.reset();
    },
    show(code) {
      requestedCode = code;
      // The contract answers any other text like an unknown code, and some of
      // it, such as a slash, would not reach getRoom's path.
      if (ROOM_CODE_TEXT.test(code)) load();
      else showState("notFound");
    },
  };
}
