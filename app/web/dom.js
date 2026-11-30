export const byTestId = (id) => document.querySelector(`[data-testid="${id}"]`);

// Disabling or hiding a control takes its focus away. Call this before doing
// so; the returned function gives the focus back unless the person moved on.
export function rememberFocus(element) {
  const hadFocus = document.activeElement === element;
  return () => {
    if (hadFocus && document.activeElement === document.body) element.focus({ preventScroll: true });
  };
}

export function showError(message) {
  byTestId("error").textContent = message;
  byTestId("error").hidden = !message;
  byTestId("error-dismiss").hidden = !message;
}

export const clearError = () => showError("");
