import { clearError, showError, byTestId, rememberFocus } from "../dom.js";

// Loads the shown room again after an action, behind what the person sees.
// load asks the server, show draws a room and gone draws Not found.
export function createReload({ context, load, show, gone }) {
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
    try {
      const room = await load();
      if (!isCurrent()) return false;
      // An older answer must not replace newer data. It also lacks what a later
      // action did, so only the latest one ends the wait.
      if (asked !== latest) return false;
      show(room);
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
    cancel() {
      waiting = [];
      latest += 1;
      button.hidden = true;
      button.disabled = false;
    },
  };
}
