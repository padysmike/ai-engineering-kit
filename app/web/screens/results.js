// How long a live page waits for the socket to show the result of an action
// before it loads the room itself.
const SOCKET_WAIT_MS = 2000;

// Waits until the page shows what an action did, so that a button chosen from
// the shown state is not usable while that state is stale.
export function createResults({ isLive, shownRoom, reload }) {
  const waiting = new Set();

  function end(wait) {
    if (!waiting.delete(wait)) return;
    clearTimeout(wait.timer);
    wait.resolve();
  }

  return {
    // Call after the server has accepted the action. hasResult tells whether a
    // room shows it.
    shown(hasResult) {
      // Without a live page, only loading the room can show the result.
      if (!isLive()) return reload();
      if (hasResult(shownRoom())) return Promise.resolve();
      return new Promise((resolve) => {
        const wait = { hasResult, resolve };
        wait.timer = setTimeout(() => reload().then(() => end(wait)), SOCKET_WAIT_MS);
        waiting.add(wait);
      });
    },
    roomShown(room) {
      for (const wait of waiting) {
        if (wait.hasResult(room)) end(wait);
      }
    },
    // No later room can show a result, so whoever waits goes on.
    end() {
      for (const wait of waiting) end(wait);
    },
    cancel() {
      for (const wait of waiting) clearTimeout(wait.timer);
      waiting.clear();
    },
  };
}
