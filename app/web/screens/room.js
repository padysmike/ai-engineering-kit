import { getRoom } from "../api.js";
import { byTestId, clearError, showError } from "../dom.js";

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
  showState("loaded");
}

export function createRoom(context) {
  const { device } = context;
  let requestedCode = "";

  async function load() {
    const isCurrent = context.watchVisit();
    showState("loading");
    try {
      const room = await getRoom(requestedCode, device.browserId());
      if (!isCurrent()) return;
      clearError();
      history.replaceState(null, "", `#/rooms/${room.code}`);
      requestedCode = room.code;
      render(room, device.presenterKey(room.code) !== null);
    } catch (error) {
      if (isCurrent()) showFailure(error);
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
    show(code) {
      requestedCode = code;
      load();
    },
  };
}
