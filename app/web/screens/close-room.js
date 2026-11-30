import { byTestId } from "../dom.js";

// The presenter's Close room control. action is what confirmations.add takes.
export function createCloseRoom({ confirmations, action }) {
  const section = document.getElementById("close-room");
  const confirmation = confirmations.add(
    {
      container: section,
      opener: byTestId("close-button"),
      panel: byTestId("close-confirm"),
      confirm: byTestId("close-confirm-button"),
      cancel: byTestId("close-cancel-button"),
    },
    action,
  );

  return {
    holdsFocus: confirmation.holdsFocus,
    showFor({ available }) {
      section.hidden = !available;
      if (!available) confirmation.close();
    },
    reset: confirmation.reset,
  };
}
