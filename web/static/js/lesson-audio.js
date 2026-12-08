(() => {
  const dialog = document.querySelector("dialog.lesson-audio");
  if (!dialog || typeof dialog.showModal !== "function") return;

  const audio = dialog.querySelector("audio");
  const links = document.querySelectorAll('.prose a[href^="/static/course/ai-engineer/"][href$=".mp3"]');
  for (const link of links) {
    link.addEventListener("click", (event) => {
      if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
      event.preventDefault();
      audio.src = link.href;
      dialog.showModal();
      audio.play().catch(() => {
        // Native controls remain available if autoplay is disabled.
      });
    });
  }

  dialog.addEventListener("close", () => {
    audio.pause();
    audio.removeAttribute("src");
    audio.load();
  });
})();
