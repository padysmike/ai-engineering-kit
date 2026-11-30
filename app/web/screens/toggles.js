import { mayHaveSucceeded } from "../api.js";
import { clearError, rememberFocus, showError } from "../dom.js";

// Handles a tap on a button that switches this browser's vote or reaction on or
// off. reload loads the room again and resolves once it has been loaded. shown
// resolves once the page shows what an accepted action did.
export function createToggle({ context, reload, shown, setBusy }) {
  // Returns once the button may be used again.
  async function showFailure(error) {
    showError(error.message);
    if (mayHaveSucceeded(error)) await reload();
    else if (error.status === 404 || error.status === 409) reload();
  }

  // send makes the request that switches to wanted. stateIn gives what a room
  // shows for the button, or undefined once its question is gone.
  return async function toggle(button, { wanted, send, stateIn }) {
    const isCurrent = context.watchVisit();
    const restoreFocus = rememberFocus(button);
    setBusy(button, true);
    try {
      await send();
      if (!isCurrent()) return;
      clearError();
      // Until the room shows the result, a second tap would repeat the first.
      await shown((room) => stateIn(room) !== !wanted);
    } catch (error) {
      if (!isCurrent()) return;
      await showFailure(error);
    }
    if (!isCurrent()) return;
    setBusy(button, false);
    restoreFocus();
  };
}
