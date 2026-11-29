import { getHealth } from "./api.js";

const byTestId = (id) => document.querySelector(`[data-testid="${id}"]`);

function showError(message) {
  byTestId("error").textContent = message;
  byTestId("error").hidden = !message;
}

async function showServiceStatus() {
  try {
    const { status } = await getHealth();
    byTestId("service-status").textContent = status;
  } catch (error) {
    byTestId("service-status").textContent = "unavailable";
    showError(error.message);
  }
}

showServiceStatus();
