import { byTestId } from "../dom.js";

// The wait before each attempt to connect again; the last one repeats.
const RETRY_DELAYS_MS = [1000, 2000, 4000, 5000];

// Keeps the shown room current. open connects and takes onRoom and onEnd, load
// asks for the room once, show draws a room and gone draws Not found. The page
// counts as live only once the current connection has sent a message.
export function createLive({ open, load, show, gone, onMessage }) {
  const status = byTestId("connection-status");
  let connection = null;
  let watching = false;
  let live = false;
  let messages = 0;
  let attempts = 0;
  let retry = null;
  // Changes whenever what is still on its way must be ignored.
  let generation = 0;

  function drop() {
    generation += 1;
    clearTimeout(retry);
    connection?.close();
    connection = null;
    live = false;
  }

  function stop() {
    watching = false;
    attempts = 0;
    status.hidden = true;
    drop();
  }

  function receive(room) {
    live = true;
    messages += 1;
    attempts = 0;
    status.hidden = true;
    show(room);
    onMessage();
  }

  function connect() {
    const mine = generation;
    connection = open({
      onRoom: (room) => {
        if (mine === generation) receive(room);
      },
      onEnd: () => {
        if (mine === generation) recover();
      },
    });
  }

  // The connection has ended: learn whether the room still exists, then connect
  // again after a wait.
  async function recover() {
    drop();
    status.hidden = false;
    const mine = generation;
    try {
      const room = await load();
      if (mine !== generation) return;
      show(room);
    } catch (error) {
      if (mine !== generation) return;
      if (error.status === 404) {
        stop();
        gone(error);
        return;
      }
    }
    const delay = RETRY_DELAYS_MS[Math.min(attempts, RETRY_DELAYS_MS.length - 1)];
    attempts += 1;
    retry = setTimeout(connect, delay);
  }

  // A sleeping phone may hold a connection that died without saying so.
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState !== "visible" || !watching) return;
    drop();
    attempts = 0;
    status.hidden = false;
    connect();
  });

  return {
    start() {
      stop();
      watching = true;
      connect();
    },
    stop,
    isLive: () => live,
    messageCount: () => messages,
  };
}
