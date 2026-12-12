// Acoustic comparison for short, known lines. Input is mono PCM at 16 kHz.
// It measures similarity to one speaker, not fluency or phoneme correctness.
const englishSpeech = (() => {
  const rate = 16000;
  const size = 512;
  const hop = 240;
  const window = Float64Array.from({ length: 400 }, (_, i) =>
    0.54 - 0.46 * Math.cos(2 * Math.PI * i / 399));
  const cos = Float64Array.from({ length: size }, (_, i) => Math.cos(2 * Math.PI * i / size));
  const sin = Float64Array.from({ length: size }, (_, i) => Math.sin(2 * Math.PI * i / size));
  const bins = Array.from({ length: 26 }, (_, i) =>
    Math.round(700 * (Math.pow(11, i / 25) - 1) * size / rate));
  const basis = Array.from({ length: 12 }, (_, k) =>
    Float64Array.from({ length: 24 }, (_, j) => Math.cos(Math.PI * (k + 1) * (j + 0.5) / 24)));

  // Mel cepstral features without the volume coefficient. Keep timing separately.
  function spectrum(samples, offset) {
    const re = new Float64Array(size);
    const im = new Float64Array(size);
    for (let i = 0, j = 0; i < window.length; i++) {
      const at = offset + i;
      re[j] = (samples[at] - 0.97 * (samples[at - 1] || 0)) * window[i];
      let bit = size >> 1;
      while (j & bit) {
        j ^= bit;
        bit >>= 1;
      }
      j |= bit;
    }
    for (let stride = 1; stride < size; stride *= 2) {
      for (let base = 0; base < size; base += 2 * stride) {
        for (let j = 0; j < stride; j++) {
          const a = base + j;
          const b = a + stride;
          const k = j * size / (2 * stride);
          const x = re[b] * cos[k] + im[b] * sin[k];
          const y = im[b] * cos[k] - re[b] * sin[k];
          re[b] = re[a] - x;
          im[b] = im[a] - y;
          re[a] += x;
          im[a] += y;
        }
      }
    }
    const bands = new Float64Array(24);
    for (let k = 0; k < bands.length; k++) {
      for (let j = bins[k]; j < bins[k + 2]; j++) {
        const weight = j <= bins[k + 1]
          ? (j - bins[k]) / (bins[k + 1] - bins[k])
          : (bins[k + 2] - j) / (bins[k + 2] - bins[k + 1]);
        bands[k] += weight * (re[j] ** 2 + im[j] ** 2);
      }
      bands[k] = Math.log(bands[k] + 1e-12);
    }
    return basis.map(vector => vector.reduce((sum, v, k) => sum + v * bands[k], 0));
  }

  function frames(samples) {
    const slices = [];
    for (let at = 0; at + window.length <= samples.length; at += hop) {
      let power = 0;
      for (let i = at; i < at + window.length; i++) power += samples[i] ** 2;
      slices.push({ at, level: Math.sqrt(power / window.length), time: (at + 200) / rate });
    }
    const levels = slices.map(f => f.level).sort((a, b) => a - b);
    const loud = levels[Math.floor(levels.length * 0.95)];
    if (!loud || loud < 0.003 || levels[Math.floor(levels.length * 0.15)] > loud * 0.55) return [];
    const active = slices.filter(f => f.level > loud * 0.04);
    if (active.length < 8) return [];
    const mean = new Float64Array(basis.length);
    for (const f of active) {
      f.values = spectrum(samples, f.at);
      f.values.forEach((x, i) => { mean[i] += x / active.length; });
    }
    // Reduce steady differences in microphone response and vocal tract length.
    for (const f of active) {
      const v = f.values.map((x, i) => x - mean[i]);
      const length = Math.hypot(...v) || 1;
      f.values = v.map(x => x / length);
    }
    return active;
  }

  // Dynamic time warping lets a learner stretch a vowel or speak more slowly.
  // Penalise repeated frames and constrain the path so words stay in order.
  function align(a, b) {
    const m = a.length;
    const n = b.length;
    const path = new Int8Array(m * n);
    let prev = new Float64Array(n + 1).fill(Infinity);
    prev[0] = 0;
    const costs = new Float64Array(m * n);
    for (let i = 1; i <= m; i++) {
      const next = new Float64Array(n + 1).fill(Infinity);
      const radius = 2 + Math.ceil(n * 0.25);
      for (let j = Math.max(1, Math.floor(n * i / m) - radius); j <= Math.min(n, n * i / m + radius); j++) {
        const pos = (i - 1) * n + j - 1;
        let distance = 1;
        for (let k = 0; k < basis.length; k++) distance -= a[i - 1].values[k] * b[j - 1].values[k];
        costs[pos] = Math.max(0, distance);
        const best = Math.min(prev[j - 1], prev[j] + 0.1, next[j - 1] + 0.1);
        path[pos] = best === prev[j - 1] ? 0 : best === prev[j] + 0.1 ? 1 : 2;
        next[j] = costs[pos] + best;
      }
      prev = next;
    }
    const pairs = [];
    for (let i = m, j = n; i && j;) {
      const pos = (i - 1) * n + j - 1;
      pairs.push({ reference: a[i - 1].time, learner: b[j - 1].time, distance: costs[pos] });
      if (path[pos] !== 2) i--;
      if (path[pos] !== 1) j--;
    }
    return pairs.reverse();
  }

  function compare(reference, recording, row) {
    const a = frames(reference);
    const b = frames(recording);
    if (!a.length || !b.length) return null;
    const pairs = align(a, b);
    const speed = b.length / a.length;
    const average = list => list.reduce((sum, p) => sum + p.distance, 0) / list.length;
    const words = row.words.map(word => {
      const span = pairs.filter(p => p.reference + row.start >= word.start && p.reference + row.start < word.end);
      if (span.length < 4) return null;
      const used = new Set(span.map(p => p.learner)).size;
      const expected = new Set(span.map(p => p.reference)).size * speed;
      return {
        start: Math.max(0, span[0].learner - 0.03),
        end: span[span.length - 1].learner + 0.03,
        ratio: used / expected,
        distance: average(span)
      };
    });
    return { distance: average(pairs), speed, words };
  }

  // Conservative middle band for different speakers and short segments.
  function tone(distance, durationWarning, word = false) {
    if (durationWarning) return 'practice';
    if (distance < (word ? 0.37 : 0.38)) return 'close';
    return distance > (word ? 0.62 : 0.56) ? 'retryLine' : 'practice';
  }

  return { compare, tone };
})();

if (typeof module !== 'undefined') module.exports = englishSpeech;
