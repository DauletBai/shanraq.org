// Use media time so that seeking and changing playback speed keep the words in sync.
async function attachEnglishPractice(panel) {
  const audio = panel.querySelector('audio');
  const list = panel.querySelector('.eng-lines');
  const options = panel.querySelector('.eng-options');
  const hide = panel.querySelector('[data-hide]');
  const role = panel.querySelector('[data-role]');
  const next = panel.querySelector('[data-continue]');
  const status = panel.querySelector('[role="status"]');
  const response = await fetch(panel.dataset.words);
  if (!response.ok) throw new Error('Word cues unavailable');
  const rows = await response.json();
  const lines = [];
  let waiting = -1;
  let frame = 0;
  let highlighted = null;

  function stopWaiting() {
    waiting = -1;
    next.hidden = true;
    status.textContent = '';
  }

  function play() {
    audio.play().catch(() => {
      status.textContent = status.dataset.error;
    });
  }

  for (const row of rows) {
    const item = document.createElement('li');
    const button = document.createElement('button');
    button.type = 'button';
    button.lang = 'en-GB';
    const speaker = document.createElement('b');
    speaker.textContent = row.role;
    button.append(speaker);
    const words = row.words.map(word => {
      const span = document.createElement('span');
      span.className = 'eng-word';
      span.textContent = word.text;
      button.append(' ', span);
      return span;
    });
    const languages = panel.dataset.language === 'en' ? ['ru', 'kz'] : [panel.dataset.language];
    for (const language of languages) {
      const translation = row.translation?.[language];
      if (!translation) continue;
      const caption = document.createElement('small');
      caption.className = 'eng-translation';
      caption.lang = language === 'kz' ? 'kk' : language;
      caption.textContent = translation;
      button.append(caption);
    }
    button.addEventListener('click', () => {
      stopWaiting();
      audio.currentTime = row.start;
      play();
    });
    item.append(button);
    list.append(item);
    lines.push({ item, words });
  }

  function sync() {
    const t = audio.currentTime;
    let active = null;
    rows.forEach((row, i) => {
      const current = t >= row.start && t < row.end;
      lines[i].item.classList.toggle('is-current', current);
      if (!current) return;
      if (role.checked && row.role === 'B' && !audio.paused) {
        audio.pause();
        waiting = i;
        next.hidden = false;
        status.textContent = status.dataset.turn;
      }
      const index = row.words.findIndex(word => t >= word.start && t < word.end);
      if (index >= 0) active = lines[i].words[index];
    });
    if (active !== highlighted) {
      highlighted?.classList.remove('is-spoken');
      active?.classList.add('is-spoken');
      highlighted = active;
    }
  }

  function tick() {
    sync();
    if (!audio.paused) frame = requestAnimationFrame(tick);
  }

  audio.addEventListener('play', () => {
    cancelAnimationFrame(frame);
    tick();
  });
  audio.addEventListener('pause', () => cancelAnimationFrame(frame));
  audio.addEventListener('timeupdate', sync);
  audio.addEventListener('ended', stopWaiting);
  audio.addEventListener('seeking', () => {
    const row = rows[waiting];
    if (row && (audio.currentTime < row.start || audio.currentTime >= row.end)) {
      stopWaiting();
    }
  });
  hide.addEventListener('change', () => {
    list.classList.toggle('words-hidden', hide.checked);
  });
  role.addEventListener('change', stopWaiting);
  options.querySelector('select').addEventListener('change', event => {
    audio.playbackRate = Number(event.target.value);
  });
  next.addEventListener('click', () => {
    if (waiting < 0) return;
    const following = rows[waiting + 1];
    stopWaiting();
    audio.currentTime = following ? following.start : audio.duration;
    if (following) play();
  });
  options.hidden = false;
}

document.querySelectorAll('[data-english-practice]').forEach(panel => {
  attachEnglishPractice(panel).catch(() => {
    const status = panel.querySelector('[role="status"]');
    status.textContent = status.dataset.error;
  });
});
