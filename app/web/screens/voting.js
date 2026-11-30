import { mayHaveSucceeded } from "../api.js";
import { clearError, rememberFocus, showError } from "../dom.js";

// send changes this browser's vote on a question. reload loads the room again
// and resolves once it has been loaded. shown resolves once the page shows what
// an accepted action did.
export function createVoting({ context, send, reload, shown, setBusy }) {
  // Returns once the button may be used again.
  async function showFailure(error) {
    showError(error.message);
    if (mayHaveSucceeded(error)) await reload();
    else if (error.status === 404 || error.status === 409) reload();
  }

  return async function toggleVote(question, button) {
    const isCurrent = context.watchVisit();
    const restoreFocus = rememberFocus(button);
    const wanted = !question.voted;
    const hasResult = (room) => room.questions.every((each) => each.id !== question.id || each.voted === wanted);
    setBusy(question.id, true);
    try {
      await send(question);
      if (!isCurrent()) return;
      clearError();
      // Until the room shows the result, a second tap would repeat the first.
      await shown(hasResult);
    } catch (error) {
      if (!isCurrent()) return;
      await showFailure(error);
    }
    if (!isCurrent()) return;
    setBusy(question.id, false);
    restoreFocus();
  };
}
