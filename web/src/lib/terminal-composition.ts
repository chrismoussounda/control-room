// A phone's keyboard composes words: xterm.js holds the letters back until the word is finished.
export function watchComposition(
  textarea: HTMLTextAreaElement,
  // Returns true to take the letters away from the terminal.
  onLetters: (letters: string) => boolean,
) {
  let composing = false;
  let ending = false;

  const end = () => {
    composing = false;
    // Leaving the field is the only way to end a composition from the page; coming back at once keeps the keyboard open.
    ending = true;
    textarea.blur();
    textarea.focus();
    ending = false;
  };
  const started = () => {
    composing = true;
  };
  const updated = (event: CompositionEvent) => {
    if (event.data && onLetters(event.data)) setTimeout(end);
  };
  const ended = () => {
    composing = false;
  };
  textarea.addEventListener("compositionstart", started);
  textarea.addEventListener("compositionupdate", updated);
  textarea.addEventListener("compositionend", ended);

  return {
    // The program must not hear of a focus that never really left.
    isEnding: () => ending,
    finish() {
      if (!composing) return;
      // xterm.js sends the held letters at once when it sees a key that is not part of the word.
      textarea.dispatchEvent(new KeyboardEvent("keydown"));
      textarea.dispatchEvent(new KeyboardEvent("keyup"));
      end();
    },
    dispose() {
      textarea.removeEventListener("compositionstart", started);
      textarea.removeEventListener("compositionupdate", updated);
      textarea.removeEventListener("compositionend", ended);
    },
  };
}
