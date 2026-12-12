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

  for (const [rowIndex, row] of rows.entries()) {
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
      audio.currentTime = rows[rowIndex].start;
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
  options.querySelector('[data-speed]').addEventListener('change', event => {
    audio.playbackRate = Number(event.target.value);
  });
  next.addEventListener('click', () => {
    if (waiting < 0) return;
    const following = rows[waiting + 1];
    stopWaiting();
    audio.currentTime = following ? following.start : audio.duration;
    if (following) play();
  });
  const captions = panel.querySelector('[data-captions]');
  captions.addEventListener('change', () => {
    list.classList.toggle('without-translation', !captions.checked);
  });
  hide.addEventListener('change', () => {
    captions.disabled = hide.checked;
  });
  options.hidden = false;
  const updateClip = attachRecall(panel, rows, audio, stopWaiting);
  const accent = options.querySelector('[data-accent]');
  const audioURL = new URL(audio.src);
  const wordsURL = new URL(panel.dataset.words, location.href);
  let selected = 'gb';

  async function setAccent(value) {
    if (accent.disabled || value === selected) return;
    accent.disabled = true;
    wordsURL.searchParams.set('accent', value);
    try {
      const response = await fetch(wordsURL);
      if (!response.ok) throw new Error('Missing accent');
      const aligned = await response.json();
      const current = rows.findLastIndex(row => row.start <= audio.currentTime);
      const resume = !audio.paused;
      const speed = Number(options.querySelector('[data-speed]').value);
      audio.pause();
      stopWaiting();
      rows.splice(0, rows.length, ...aligned);
      audioURL.searchParams.set('accent', value);
      audio.src = audioURL.href;
      audio.defaultPlaybackRate = speed;
      audio.playbackRate = speed;
      audio.currentTime = rows[Math.max(0, current)].start;
      updateClip();
      for (const node of panel.querySelectorAll('[lang^="en-"]')) {
        node.lang = value === 'us' ? 'en-US' : 'en-GB';
      }
      selected = value;
      if (resume) play();
    } catch {
      accent.value = selected;
      status.textContent = status.dataset.error;
    } finally {
      accent.disabled = false;
    }
  }

  accent.addEventListener('change', async () => {
    await setAccent(accent.value);
    try {
      localStorage.setItem('english-accent', selected);
    } catch {
      // Switching still works for this lesson.
    }
  });
  try {
    if (localStorage.getItem('english-accent') === 'us') {
      accent.value = 'us';
      await setAccent('us');
    }
  } catch {
    // British audio is the default for a new browser.
  }
}

document.querySelectorAll('[data-english-practice]').forEach(panel => {
  attachEnglishPractice(panel).catch(() => {
    const status = panel.querySelector('[role="status"]');
    status.textContent = status.dataset.error;
  });
});

// Keep only the next review date and step in this browser.
function reviewState(slug) {
  try {
    return JSON.parse(localStorage.getItem('english-review:' + slug)) || {};
  } catch {
    return {};
  }
}

function scheduleReview(slug, assisted, label) {
  const previous = reviewState(slug);
  const date = new Date();
  if (!assisted && previous.due > date.getTime()) return;
  const step = assisted ? 0 : Math.min(previous.step ?? 0, 2);
  date.setDate(date.getDate() + [1, 3, 7][step]);
  date.setHours(0, 0, 0, 0);
  try {
    localStorage.setItem('english-review:' + slug, JSON.stringify({
      due: date.getTime(),
      step: assisted ? 0 : step + 1
    }));
    label.textContent = label.dataset.review + ' · ' + date.toLocaleDateString(document.documentElement.lang || undefined);
    label.hidden = false;
  } catch {
    // The exercise also works when storage is disabled.
  }
}

window.addEventListener('pageshow', () => {
  document.querySelectorAll('[data-due]').forEach(label => {
    label.hidden = !(reviewState(label.dataset.due).due <= Date.now());
  });
});

function attachRecall(panel, rows, audio, stopWaiting) {
  const lab = panel.querySelector('[data-recall]');
  const tiles = lab.querySelector('[data-tiles]');
  const built = lab.querySelector('[data-built]');
  const feedback = lab.querySelector('[data-feedback]');
  const advance = lab.querySelector('[data-advance]');
  const hint = lab.querySelector('[data-hint]');
  const sample = lab.querySelector('[data-sample]');
  const slug = new URL(panel.dataset.words, location.href).searchParams.get('scene');
  const clip = new Audio();
  clip.preload = 'none';
  clip.src = audio.src;
  const voice = attachVoice(lab, clip);
  let index = 0;
  let position = 0;
  let assisted = false;
  let frame = 0;

  function stopClip() {
    cancelAnimationFrame(frame);
    clip.pause();
  }

  function checkEnd() {
    if (clip.currentTime >= rows[index].end) stopClip();
    if (!clip.paused) frame = requestAnimationFrame(checkEnd);
  }

  clip.addEventListener('playing', () => {
    cancelAnimationFrame(frame);
    checkEnd();
  });
  clip.addEventListener('timeupdate', () => {
    if (clip.currentTime >= rows[index].end) stopClip();
  });
  audio.addEventListener('ratechange', () => {
    clip.playbackRate = audio.playbackRate;
  });
  sample.addEventListener('click', () => {
    voice?.stopPlayback();
    clip.currentTime = rows[index].start;
    clip.playbackRate = audio.playbackRate;
    clip.play().catch(error => {
      if (error.name !== 'AbortError') feedback.textContent = panel.querySelector('.eng-status').dataset.error;
    });
  });

  function wordKey(text) {
    return text.toLowerCase().replace(/[.,!?]/g, '');
  }

  function choose(button) {
    const words = rows[index].words;
    if (button.textContent !== wordKey(words[position].text)) {
      assisted = true;
      feedback.textContent = feedback.dataset.retry;
      return;
    }
    button.disabled = true;
    tiles.querySelector('.is-hint')?.classList.remove('is-hint');
    position++;
    built.textContent = words.slice(0, position).map(word => word.text).join(' ');
    feedback.textContent = '';
    if (position < words.length) return;
    hint.disabled = true;
    feedback.textContent = feedback.dataset.correct;
    const last = index === rows.length - 1;
    advance.textContent = last ? advance.dataset.again : advance.dataset.next;
    advance.hidden = false;
    if (last) scheduleReview(slug, assisted, lab.querySelector('[data-review]'));
  }

  hint.addEventListener('click', () => {
    assisted = true;
    const expected = wordKey(rows[index].words[position].text);
    const button = Array.from(tiles.children).find(tile => !tile.disabled && tile.textContent === expected);
    button.classList.add('is-hint');
    button.focus();
  });

  function showLine() {
    stopClip();
    voice?.clear();
    position = 0;
    built.textContent = '';
    feedback.textContent = '';
    advance.hidden = true;
    hint.disabled = false;
    lab.querySelector('[data-count]').textContent = (index + 1) + ' / ' + rows.length;
    const words = rows[index].words.map(word => wordKey(word.text));
    const original = words.join(' ');
    for (let i = words.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [words[i], words[j]] = [words[j], words[i]];
    }
    if (words.join(' ') === original) words.push(words.shift());
    tiles.replaceChildren();
    for (const word of words) {
      const button = document.createElement('button');
      button.type = 'button';
      button.textContent = word;
      button.addEventListener('click', () => choose(button));
      tiles.append(button);
    }
  }

  advance.addEventListener('click', () => {
    index = (index + 1) % rows.length;
    if (index === 0) assisted = false;
    showLine();
    sample.focus();
  });
  lab.addEventListener('toggle', () => {
    audio.pause();
    stopWaiting();
    panel.querySelector('.eng-lines').hidden = lab.open;
    audio.hidden = lab.open;
    for (const box of panel.querySelectorAll('.eng-options input')) {
      box.closest('label').hidden = lab.open;
    }
    if (lab.open) {
      index = 0;
      assisted = false;
      showLine();
    } else {
      stopClip();
      voice?.clear();
    }
  });
  window.addEventListener('pagehide', () => {
    stopClip();
    voice?.clear();
  });
  lab.hidden = false;
  return () => {
    stopClip();
    clip.src = audio.src;
  };
}

// The recording is held only in memory for comparison with the current line.
function attachVoice(lab, clip) {
  if (!window.MediaRecorder || !window.AudioContext || !navigator.mediaDevices?.getUserMedia) return;
  const field = lab.querySelector('[data-voice]');
  const record = field.querySelector('[data-record]');
  const stop = field.querySelector('[data-stop]');
  const mine = field.querySelector('[data-mine]');
  const remove = field.querySelector('[data-clear]');
  const failure = field.querySelector('[data-failure]');
  const sample = lab.querySelector('[data-sample]');
  let recorder;
  let timer;
  let context;
  let buffer;
  let source;
  let generation = 0;

  function stopPlayback() {
    source?.stop();
    source = null;
  }

  function finish() {
    clearTimeout(timer);
    if (recorder?.state === 'recording') recorder.stop();
    recorder?.stream.getTracks().forEach(track => track.stop());
    recorder = null;
    stop.hidden = true;
    sample.disabled = false;
    record.hidden = false;
    record.disabled = false;
  }

  function clear() {
    generation++;
    finish();
    stopPlayback();
    buffer = null;
    mine.hidden = true;
    remove.hidden = true;
    failure.hidden = true;
    context?.close();
    context = null;
  }

  record.addEventListener('click', async () => {
    clear();
    const current = generation;
    clip.pause();
    record.disabled = true;
    sample.disabled = true;
    let stream;
    try {
      context = new AudioContext();
      await context.resume();
      if (current !== generation) return;
      stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      if (current !== generation) {
        stream.getTracks().forEach(track => track.stop());
        return;
      }
      recorder = new MediaRecorder(stream);
      const chunks = [];
      recorder.ondataavailable = event => chunks.push(event.data);
      recorder.onstop = async () => {
        if (current !== generation) return;
        finish();
        try {
          const data = await new Blob(chunks).arrayBuffer();
          if (current !== generation) return;
          const decoded = await context.decodeAudioData(data);
          if (current !== generation) return;
          buffer = decoded;
          mine.hidden = false;
          remove.hidden = false;
        } catch {
          if (current === generation) failure.hidden = false;
        }
      };
      recorder.start();
      record.hidden = true;
      stop.hidden = false;
      timer = setTimeout(finish, 15000);
    } catch {
      stream?.getTracks().forEach(track => track.stop());
      if (current !== generation) return;
      clear();
      failure.hidden = false;
    }
  });
  stop.addEventListener('click', finish);
  remove.addEventListener('click', clear);
  mine.addEventListener('click', () => {
    clip.pause();
    stopPlayback();
    context.resume();
    source = context.createBufferSource();
    source.buffer = buffer;
    source.connect(context.destination);
    source.start();
  });
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) {
      clip.pause();
      if (recorder) finish();
      else if (record.disabled) clear();
      stopPlayback();
    }
  });
  field.hidden = false;
  return { clear, stopPlayback };
}
