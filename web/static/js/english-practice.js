// Use media time so that seeking and changing playback speed keep the words in sync.
async function attachLanguagePractice(panel) {
  const kazakh = panel.hasAttribute('data-kazakh-practice');
  const target = kazakh ? 'kz' : 'en';
  const audio = panel.querySelector('audio');
  const list = panel.querySelector('.eng-lines');
  const options = panel.querySelector('.eng-options');
  const hide = panel.querySelector('[data-hide]');
  const role = panel.querySelector('[data-role]');
  const next = panel.querySelector('[data-continue]');
  const status = panel.querySelector('.eng-status');
  const response = await fetch(panel.dataset.words);
  if (!response.ok) throw new Error('Word cues unavailable');
  const rows = await response.json();
  const lines = [];
  let evidence = -1;
  let waiting = -1;
  let frame = 0;
  let highlighted = null;

  function stopWaiting() {
    evidence = -1;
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
    button.lang = kazakh ? 'kk' : 'en-GB';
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
    const languages = panel.dataset.language === target
      ? Object.keys(row.translation || {})
      : [panel.dataset.language];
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
    if (evidence >= 0 && t >= rows[evidence].end) {
      evidence = -1;
      audio.pause();
    }
    let active = null;
    rows.forEach((row, i) => {
      const current = t >= row.start && t < row.end;
      lines[i].item.classList.toggle('is-current', current);
      if (!current) return;
      if (evidence < 0 && role.checked && row.role === 'B' && !audio.paused) {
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
  hide.dispatchEvent(new Event('change'));
  attachListening(panel, rows, index => {
    stopWaiting();
    evidence = index;
    audio.currentTime = rows[index].start;
    play();
  });
  options.hidden = false;
  const updateClip = attachRecall(panel, rows, audio, stopWaiting);
  const accent = options.querySelector('[data-accent]');
  const audioURL = new URL(audio.src);
  const wordsURL = new URL(panel.dataset.words, location.href);
  const parameter = kazakh ? 'voice' : 'accent';
  const preference = kazakh ? 'kazakh-voice' : 'english-accent';
  let selected = accent.value;

  async function setAccent(value) {
    if (accent.disabled || value === selected) return;
    accent.disabled = true;
    wordsURL.searchParams.set(parameter, value);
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
      audioURL.searchParams.set(parameter, value);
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
      localStorage.setItem(preference, selected);
    } catch {
      // Switching still works for this lesson.
    }
  });
  try {
    const saved = localStorage.getItem(preference);
    if (saved && Array.from(accent.options).some(option => option.value === saved)) {
      accent.value = saved;
      await setAccent(saved);
    }
  } catch {
    // The first voice is available even when storage is disabled.
  }
}

document.querySelectorAll('[data-english-practice], [data-kazakh-practice]').forEach(panel => {
  attachLanguagePractice(panel).catch(() => {
    const status = panel.querySelector('.eng-status');
    status.textContent = status.dataset.error;
  });
});

// Keep only the next review date and step in this browser.
function reviewKey(slug) {
  return (slug.startsWith('kazakh-language-') ? 'kazakh-review:' : 'english-review:') + slug;
}

function reviewState(slug) {
  try {
    return JSON.parse(localStorage.getItem(reviewKey(slug))) || {};
  } catch {
    return {};
  }
}

function scheduleReview(slug, assisted, label) {
  const previous = reviewState(slug);
  const date = new Date();
  if (!assisted && previous.due > date.getTime()) return;
  const step = assisted ? 0 : Math.min(previous.step ?? 0, 2);
  const intervals = slug.startsWith('kazakh-language-') ? [1, 7, 30] : [1, 3, 7];
  date.setDate(date.getDate() + intervals[step]);
  date.setHours(0, 0, 0, 0);
  try {
    localStorage.setItem(reviewKey(slug), JSON.stringify({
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

// Question metadata comes from the initial transcript. The cue times always
// come from the current accent, including after the learner switches voices.
function attachListening(panel, rows, playLine) {
  const box = panel.querySelector('[data-meaning]');
  const index = rows.findIndex(row => row.listening);
  const task = rows[index]?.listening?.[panel.dataset.language];
  if (!task) return;
  const reply = box.querySelector('[data-reply]');
  const answers = box.querySelector('[data-answers]');
  box.querySelector('[data-question]').textContent = task.question;
  const choices = [...task.choices];
  for (let i = choices.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [choices[i], choices[j]] = [choices[j], choices[i]];
  }
  for (const choice of choices) {
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = choice;
    button.addEventListener('click', () => {
      for (const option of answers.children) option.setAttribute('aria-pressed', String(option === button));
      const correct = choice === task.choices[0];
      reply.textContent = correct ? reply.dataset.ok : reply.dataset.again;
      if (!correct) playLine(index);
    });
    answers.append(button);
  }
  box.querySelector('[data-evidence]').addEventListener('click', () => playLine(index));
  box.hidden = false;
}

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
  let index = 0;
  const voice = attachVoice(lab, clip, () => rows[index]);
  if (panel.hasAttribute('data-kazakh-practice')) {
    // Keep the original word recordings and the dialogue from overlapping.
    panel.addEventListener('kazakh-example', () => {
      audio.pause();
      clip.pause();
      voice?.stopPlayback();
    });
    for (const event of ['play', 'click']) {
      panel.addEventListener(event, () => document.dispatchEvent(new Event('kazakh-dialogue')), true);
    }
  }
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
    const meaning = panel.querySelector('[data-meaning]');
    if (meaning.querySelector('[data-answers] button')) meaning.hidden = lab.open;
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
    voice?.clear();
    clip.src = audio.src;
  };
}

// The recording is held only in memory for comparison with the current line.
function attachVoice(lab, clip, getRow) {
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

  const compare = field.querySelector('[data-compare]');
  const result = field.querySelector('[data-result]');
  compare.addEventListener('change', () => {
    resetResult();
    if (buffer && compare.checked) analyse(generation);
  });
  const labels = result.dataset;
  const verdict = result.querySelector('[data-verdict]');
  const timing = result.querySelector('[data-timing]');
  const breakdown = result.querySelector('[data-breakdown]');
  const segments = result.querySelector('[data-segments]');
  const advice = result.querySelector('[data-advice]');
  const segmentPlay = result.querySelector('[data-segment-play]');
  let model;
  let modelURL;

  function resetResult() {
    result.hidden = true;
    breakdown.open = false;
    breakdown.hidden = true;
    timing.hidden = true;
    segments.replaceChildren();
    segmentPlay.hidden = true;
    segmentPlay.onclick = null;
    advice.textContent = '';
    verdict.textContent = '';
    delete verdict.dataset.tone;
  }

  function playPart(sound, start, end, speed = 1) {
    clip.pause();
    stopPlayback();
    context.resume();
    source = context.createBufferSource();
    source.buffer = sound;
    source.playbackRate.value = speed;
    source.connect(context.destination);
    source.start(0, start, end - start);
  }

  function tip(text, part) {
    if (labels.vowel) {
      const word = text.toLowerCase();
      if (word.includes('ы')) return labels.vowel;
      if (word.includes('ң')) return labels.nasal;
      if (word.includes('ә')) return labels.front;
      if (/[өү]/.test(word)) return labels.rounded;
      if (word.includes('қ')) return labels.back;
    }
    const key = text.toLowerCase().replace(/[^a-z]/g, '');
    if (/^(three|think|thank|thanks|thirty|thirteen|thursday)$/.test(key)) return labels.th;
    if (/^w(e|hat|ater|here|hen|hich|ould|ith|ant|as|ere|ill)/.test(key)) return labels.w;
    if (key === 'six') return labels.six;
    if (/^(instead|enough|hello|again)$/.test(key)) return labels.stress;
    return part.ratio < 0.6 ? labels.shortWord : part.ratio > 1.6 ? labels.longWord : labels.listenWord;
  }

  function showResult(row, comparison) {
    if (!comparison) {
      verdict.textContent = labels.quiet;
      return;
    }
    const { words, speed, distance } = comparison;
    const durationWarning = speed < 0.52 || speed > 2.2;
    const tone = englishSpeech.tone(distance, durationWarning);
    verdict.dataset.tone = tone;
    verdict.textContent = labels[tone];
    if (durationWarning) {
      timing.hidden = false;
      timing.textContent = speed < 1 ? labels.brief : labels.long;
      return;
    }
    breakdown.hidden = false;
    let focus = -1;
    function select(i) {
      const word = row.words[i];
      const part = words[i];
      for (const [index, button] of Array.from(segments.children).entries()) {
        button.setAttribute('aria-pressed', String(index === i));
      }
      const level = segments.children[i].dataset.tone;
      advice.textContent = word.text + ' · ' + labels[level] + (part ? ' · ' + tip(word.text, part) : '');
      segmentPlay.hidden = !part;
      segmentPlay.onclick = part ? () => playPart(buffer, part.start, part.end) : null;
    }
    row.words.forEach((word, i) => {
      const part = words[i];
      const button = document.createElement('button');
      button.type = 'button';
      const level = part ? englishSpeech.tone(part.distance, false, true) : 'uncertain';
      const mark = { close: '✓', practice: '≈', retryLine: '↻', uncertain: '·' }[level];
      button.dataset.tone = level;
      button.textContent = mark + ' ' + word.text;
      button.setAttribute('aria-label', word.text + ' · ' + labels[level]);
      button.addEventListener('click', () => {
        select(i);
        playPart(model, Math.max(row.start, word.start - 0.025), Math.min(row.end, word.end + 0.025), clip.playbackRate);
      });
      segments.append(button);
      if (part && (focus < 0 || part.distance > words[focus].distance)) focus = i;
    });
    select(Math.max(focus, 0));
  }

  async function analyse(current) {
    const row = getRow();
    const url = clip.src;
    result.hidden = false;
    verdict.textContent = labels.checking;
    try {
      // Decode at a fixed rate independently of the device or playback speed.
      const offline = new OfflineAudioContext(1, 1, 16000);
      const resample = new OfflineAudioContext(1, Math.ceil(buffer.duration * 16000), 16000);
      const input = resample.createBufferSource();
      input.buffer = buffer;
      input.connect(resample.destination);
      input.start();
      const recording = await resample.startRendering();
      if (current !== generation) return;
      if (modelURL !== url) {
        const response = await fetch(url);
        if (!response.ok) throw new Error('Reference unavailable');
        const decoded = await offline.decodeAudioData(await response.arrayBuffer());
        if (current !== generation) return;
        model = decoded;
        modelURL = url;
      }
      const reference = model.getChannelData(0).subarray(Math.round(row.start * 16000), Math.round(row.end * 16000));
      if (!compare.checked) return;
      showResult(row, englishSpeech.compare(reference, recording.getChannelData(0), row));
    } catch {
      if (current === generation) verdict.textContent = labels.noModel;
    }
  }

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
    resetResult();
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
          if (compare.checked) await analyse(current);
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
  mine.addEventListener('click', () => playPart(buffer, 0, buffer.duration));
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

// The two skills are self-reported, never inferred from quiz or audio scores.
function attachLevels(panel) {
  const key = panel.dataset.levels + '-self-assessment-v1';
  const answers = Array.from(panel.querySelectorAll('input[type="radio"]'));
  const outputs = Array.from(panel.querySelectorAll('[data-skill]'));
  const unset = outputs[0].textContent;
  const warning = panel.querySelector('[data-transient]');

  function render() {
    const selected = {};
    for (const output of outputs) {
      const skill = output.dataset.skill;
      const answer = answers.find(input => input.name === skill && input.checked);
      output.textContent = answer ? answer.closest('label').querySelector('b').textContent : unset;
      if (answer) selected[skill] = answer.value;
    }
    return selected;
  }

  function save() {
    const selected = render();
    try {
      if (Object.keys(selected).length) localStorage.setItem(key, JSON.stringify(selected));
      else localStorage.removeItem(key);
      warning.hidden = true;
    } catch {
      warning.hidden = false;
    }
  }

  function restore() {
    try {
      const selected = JSON.parse(localStorage.getItem(key)) || {};
      for (const input of answers) input.checked = input.value === selected[input.name];
    } catch {
      warning.hidden = false;
    }
    render();
  }

  panel.addEventListener('change', save);
  panel.querySelector('[data-reset]').addEventListener('click', () => {
    for (const input of answers) input.checked = false;
    save();
  });
  window.addEventListener('pageshow', restore);
  restore();
}

document.querySelectorAll('[data-levels]').forEach(attachLevels);
