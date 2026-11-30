import { mayHaveSucceeded } from "../api.js";
import { clearError, showError } from "../dom.js";

// The page's confirmations of actions that cannot be undone. Only one is open at
// a time, and while one waits for its request, no other can be opened.
export function createConfirmations() {
  const members = new Set();
  let waiting = null;

  function disableOtherOpeners() {
    for (const member of members) member.opener.disabled = waiting !== null && waiting !== member;
  }

  function closeAllBut(kept) {
    for (const member of members) {
      if (member !== kept) member.show(false);
    }
  }

  return {
    // container holds the opener and the panel with Confirm and Cancel. action
    // has send, reload, which loads the room again and resolves once it has been
    // loaded, shown, which resolves once the page shows a room that hasResult
    // accepts, keyRefused, for a presenter key the server rejects, and context.
    add({ container, opener, panel, confirm, cancel }, { context, send, reload, shown, hasResult, keyRefused }) {
      let hadFocus = false;
      const member = {
        opener,
        show(open) {
          panel.hidden = !open;
          opener.hidden = open;
        },
      };

      function setPending(pending) {
        confirm.disabled = pending;
        cancel.disabled = pending;
        if (pending) waiting = member;
        else if (waiting === member) waiting = null;
        disableOtherOpeners();
      }

      // Returns once the buttons may be used again.
      async function showFailure(error) {
        showError(error.message);
        if (error.status === 403) keyRefused();
        else if (mayHaveSucceeded(error)) await reload();
        else if (error.status === 404 || error.status === 409) reload();
      }

      async function act() {
        const isCurrent = context.watchVisit();
        hadFocus = container.contains(document.activeElement);
        setPending(true);
        try {
          await send();
          if (!isCurrent()) return;
          clearError();
          // Until the room shows the result, a second tap would repeat the first.
          await shown(hasResult);
        } catch (error) {
          if (!isCurrent()) return;
          await showFailure(error);
        }
        if (!isCurrent()) return;
        setPending(false);
        if (hadFocus && confirm.checkVisibility() && document.activeElement === document.body) confirm.focus();
      }

      opener.addEventListener("click", () => {
        closeAllBut(member);
        member.show(true);
        cancel.focus();
      });
      cancel.addEventListener("click", () => {
        member.show(false);
        opener.focus();
      });
      confirm.addEventListener("click", () => {
        if (waiting !== member) act();
      });
      members.add(member);
      disableOtherOpeners();

      return {
        // Whether taking these controls away would take the focus, also while a
        // pending request has them disabled.
        holdsFocus() {
          return (
            container.contains(document.activeElement) ||
            (waiting === member && hadFocus && document.activeElement === document.body)
          );
        },
        close: () => member.show(false),
        reset() {
          setPending(false);
          hadFocus = false;
          member.show(false);
        },
        // For controls that leave the page for good.
        remove() {
          setPending(false);
          members.delete(member);
        },
      };
    },
  };
}
