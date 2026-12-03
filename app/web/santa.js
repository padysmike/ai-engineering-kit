const santaShownMillis = 2000;
const mutedKey = "muted";
const jingleNotesHertz = [784, 659, 784, 1047];
const jingleNoteSeconds = 0.15;
const jingleVolume = 0.2;

const santa = () => document.querySelector('[data-testid="santa"]');
const muteButton = () => document.querySelector('[data-testid="mute"]');

let hideTimer = 0;
let audioContext = null;

function isMuted() {
  return localStorage.getItem(mutedKey) === "true";
}

function showSanta(action) {
  clearTimeout(hideTimer);
  santa().dataset.action = action;
  santa().toggleAttribute("hidden", false);
  hideTimer = setTimeout(() => {
    santa().dataset.action = "none";
    santa().toggleAttribute("hidden", true);
  }, santaShownMillis);
}

function scheduleNote(context, hertz, startSeconds) {
  const oscillator = context.createOscillator();
  const gain = context.createGain();
  oscillator.frequency.value = hertz;
  gain.gain.setValueAtTime(jingleVolume, startSeconds);
  gain.gain.exponentialRampToValueAtTime(0.001, startSeconds + jingleNoteSeconds);
  oscillator.connect(gain).connect(context.destination);
  oscillator.start(startSeconds);
  oscillator.stop(startSeconds + jingleNoteSeconds);
}

// unlockSantaSound starts Web Audio inside the click that asks, because
// browsers, iOS Safari most strictly, allow sound only from a user gesture
// and not after the wait for the server. A browser without Web Audio stays
// silent without an error.
export function unlockSantaSound() {
  if (isMuted()) return;
  try {
    audioContext ??= new AudioContext();
    audioContext.resume().catch(() => {});
  } catch {
    audioContext = null;
  }
}

// scheduleJingle returns whether the notes were scheduled.
function scheduleJingle() {
  if (!audioContext) return false;
  try {
    const start = audioContext.currentTime;
    jingleNotesHertz.forEach((hertz, i) => scheduleNote(audioContext, hertz, start + i * jingleNoteSeconds));
    return true;
  } catch {
    return false;
  }
}

function countSoundPlayed() {
  document.body.dataset.soundsPlayed = String(Number(document.body.dataset.soundsPlayed ?? 0) + 1);
}

export function santaWaves() {
  showSanta("waving");
}

export function santaGestures() {
  showSanta("gesturing");
  if (!isMuted() && scheduleJingle()) countSoundPlayed();
}

function showMuted() {
  muteButton().setAttribute("aria-pressed", String(isMuted()));
}

export function setUpMute() {
  showMuted();
  muteButton().addEventListener("click", () => {
    localStorage.setItem(mutedKey, String(!isMuted()));
    showMuted();
  });
}
