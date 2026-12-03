// A room has two addresses: its own, which shows the participant view, and the
// presenter's, which ends in /present.
const ROOM_ROUTE = /^#\/rooms\/([^/]+)(\/.*)?$/;
const PRESENTER_SUFFIX = "/present";

export const roomAddress = (code, presenting) =>
  `#/rooms/${encodeURIComponent(code)}${presenting ? PRESENTER_SUFFIX : ""}`;

function decodedSegment(segment) {
  try {
    return decodeURIComponent(segment);
  } catch {
    return segment;
  }
}

// The room that an address names, or null for an address of no room. known is
// false when the address goes on after the code with anything but /present.
export function parseRoomAddress(hash) {
  const match = ROOM_ROUTE.exec(hash);
  if (!match) return null;
  const [, segment, rest = ""] = match;
  const suffix = rest.replace(/\/$/, "");
  return {
    code: decodedSegment(segment),
    presenting: suffix === PRESENTER_SUFFIX,
    known: suffix === "" || suffix === PRESENTER_SUFFIX,
  };
}
