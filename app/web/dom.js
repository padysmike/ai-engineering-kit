export const byTestId = (id) => document.querySelector(`[data-testid="${id}"]`);

export function showError(message) {
  byTestId("error").textContent = message;
  byTestId("error").hidden = !message;
  byTestId("error-dismiss").hidden = !message;
}

export const clearError = () => showError("");
