// The only module that talks to the server. One exported function per
// operationId in api/openapi.yaml, with the same name.

const REQUEST_TIMEOUT_MS = 10_000;
const UNREACHABLE_MESSAGE = "Could not reach the server";

export class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

async function errorMessage(response) {
  const text = (await response.text()).trim();
  try {
    return JSON.parse(text).message || text;
  } catch {
    return text || `Request failed (${response.status})`;
  }
}

async function send(method, path, { token, headers = {}, body }) {
  const allHeaders = { ...headers };
  if (token) allHeaders.Authorization = `Bearer ${token}`;
  if (body !== undefined) allHeaders["Content-Type"] = "application/json";
  const response = await fetch(path, {
    method,
    headers: allHeaders,
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: "no-store",
    signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
  });
  if (!response.ok) {
    throw new ApiError(response.status, await errorMessage(response));
  }
  return response.status === 204 ? null : response.json();
}

async function request(method, path, options = {}) {
  try {
    return await send(method, path, options);
  } catch (error) {
    if (error instanceof ApiError) throw error;
    throw new ApiError(0, UNREACHABLE_MESSAGE);
  }
}

// Whether the server may have done what was asked although the request failed.
export const mayHaveSucceeded = (error) => error.status === 0 || error.status >= 500;

export const getHealth = () => request("GET", "/healthz");

export const openRoom = () => request("POST", "/api/rooms");

export const getRoom = (code, browserId) =>
  request("GET", `/api/rooms/${encodeURIComponent(code)}`, { headers: { "X-Browser-Id": browserId } });

// An image element loads this address, so it needs no fetch.
export const getRoomQrCode = (code) => `/api/rooms/${encodeURIComponent(code)}/qr`;

export const markQuestionAnswered = (code, questionId, presenterKey) =>
  request("PUT", `/api/rooms/${encodeURIComponent(code)}/questions/${encodeURIComponent(questionId)}/answered`, {
    token: presenterKey,
  });

export const closeRoom = (code, presenterKey) =>
  request("PUT", `/api/rooms/${encodeURIComponent(code)}/closed`, { token: presenterKey });

export const postQuestion = (code, text) =>
  request("POST", `/api/rooms/${encodeURIComponent(code)}/questions`, { body: { text } });

const votePath = (code, questionId) =>
  `/api/rooms/${encodeURIComponent(code)}/questions/${encodeURIComponent(questionId)}/vote`;

export const upvoteQuestion = (code, questionId, browserId) =>
  request("PUT", votePath(code, questionId), { headers: { "X-Browser-Id": browserId } });

export const takeBackVote = (code, questionId, browserId) =>
  request("DELETE", votePath(code, questionId), { headers: { "X-Browser-Id": browserId } });

const reactionPath = (code, questionId, emoji) =>
  `/api/rooms/${encodeURIComponent(code)}/questions/${encodeURIComponent(questionId)}/reactions/${encodeURIComponent(emoji)}`;

export const reactToQuestion = (code, questionId, emoji, browserId) =>
  request("PUT", reactionPath(code, questionId, emoji), { headers: { "X-Browser-Id": browserId } });

export const removeReaction = (code, questionId, emoji, browserId) =>
  request("DELETE", reactionPath(code, questionId, emoji), { headers: { "X-Browser-Id": browserId } });

// Opens the socket that sends the room at once and after every change. onEnd is
// called when the connection ends by itself; after close() nothing is called.
// The browser id goes in the first message, never in the address.
export function watchRoom(code, browserId, { onRoom, onEnd }) {
  const scheme = location.protocol === "https:" ? "wss:" : "ws:";
  const socket = new WebSocket(`${scheme}//${location.host}/api/rooms/${encodeURIComponent(code)}/updates`);
  socket.onopen = () => socket.send(JSON.stringify({ browserId }));
  socket.onmessage = (event) => onRoom(JSON.parse(event.data));
  socket.onclose = () => onEnd();
  return {
    close() {
      socket.onopen = socket.onmessage = socket.onclose = null;
      socket.close();
    },
  };
}
