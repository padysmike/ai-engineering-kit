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

  // Resolves to whether this request loaded the room or found it gone.
  async function ask() {
    const isCurrent = context.watchVisit();
    const asked = ++latest;
    try {
      const room = await load();
      if (!isCurrent()) return false;
      // An answer older than the latest request must not replace newer data.
      if (asked === latest) show(room);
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
