// The only module that talks to the server. One exported function per
// operationId in api/openapi.yaml, with the same name.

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

async function request(method, path, { token, body } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  let response;
  try {
    response = await fetch(path, { method, headers, body: body === undefined ? undefined : JSON.stringify(body), cache: "no-store" });
  } catch {
    throw new ApiError(0, "Could not reach the server");
  }
  if (!response.ok) {
    throw new ApiError(response.status, await errorMessage(response));
  }
  return response.status === 204 ? null : response.json();
}

export const getHealth = () => request("GET", "/healthz");

export const createRoom = () => request("POST", "/api/rooms");
export const joinRoom = (roomCode) => request("POST", `/api/rooms/${encodeURIComponent(roomCode)}/participants`);
export const getRoom = (roomCode, token) => request("GET", `/api/rooms/${encodeURIComponent(roomCode)}`, { token });
export const askQuestion = (roomCode, token, text) =>
  request("POST", `/api/rooms/${encodeURIComponent(roomCode)}/questions`, { token, body: { text } });
export const upvoteQuestion = (roomCode, token, questionId) =>
  request("POST", `/api/rooms/${encodeURIComponent(roomCode)}/questions/${encodeURIComponent(questionId)}/upvotes`, { token });
