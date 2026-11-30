import { clearError, showError, byTestId, rememberFocus } from "../dom.js";

// Loads the shown room again after an action, behind what the person sees.
// load asks the server, show draws a room and gone draws Not found. live tells
// whether the socket keeps the room current and how many messages it has sent.
export function createReload({ context, load, show, gone, live }) {
  const button = byTestId("reload-room-button");
  let latest = 0;
  let waiting = [];

  function finishWaiting() {
    button.hidden = true;
    for (const resolve of waiting.splice(0)) resolve();
  }

  // Resolves to whether this request loaded the room to show or found it gone.
  async function ask() {
    const isCurrent = context.watchVisit();
    const asked = ++latest;
    const messagesBefore = live.messageCount();
    try {
      const room = await load();
      if (!isCurrent()) return false;
      // An older answer must not replace newer data. It also lacks what a later
      // action did, so only the latest one ends the wait.
      if (asked !== latest) return false;
      // A socket message that came after the request is newer than its answer.
      // The load succeeded all the same, so it ends the wait.
      if (!live.isLive() || live.messageCount() === messagesBefore) show(room);
    } catch (error) {
      if (!isCurrent()) return false;
      if (error.status !== 404) {
        if (asked === latest) offerReload(error);
        return false;
      }
      gone(error);
    }
    finishWaiting();
    return true;
  }

  function offerReload(error) {
    showError(error.message);
    button.hidden = false;
  }

  button.addEventListener("click", async () => {
    const restoreFocus = rememberFocus(button);
    button.disabled = true;
    const loaded = await ask();
    button.disabled = false;
    if (loaded) clearError();
    else restoreFocus();
  });

  return {
    // Resolves once the room has been loaded, also by the Reload room button.
    start() {
      return new Promise((resolve) => {
        waiting.push(resolve);
        ask();
      });
    },
    // A socket message shows the room too, so after a failed load it ends the
    // wait that only Reload room could end.
    messageArrived() {
      if (!button.hidden) finishWaiting();
    },
    // The room is gone, so there is nothing left to load: whoever waits goes on.
    end() {
      latest += 1;
      button.disabled = false;
      finishWaiting();
    },
    cancel() {
      waiting = [];
      latest += 1;
      button.hidden = true;
      button.disabled = false;
    },
  };
}
