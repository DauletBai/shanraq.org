const test = require('node:test');
const assert = require('node:assert/strict');
const speech = require('../../web/static/js/english-speech.js');

const row = { start: 2, words: [{start: 2, end: 2.5}, {start: 2.5, end: 3}] };
const sample = Float32Array.from({length: 16000}, (_, i) => {
  const t = i / 16000;
  const f = t < 0.5 ? 320 : 810;
  return Math.sin(2 * Math.PI * f * t) * Math.sin(2 * Math.PI * t) ** 2;
});

test('silence, a steady tone and a click have no pronunciation rating', () => {
  for (const sound of [new Float32Array(16000), sample.map((_, i) => Math.sin(i)), Float32Array.of(1)]) {
    assert.equal(speech.compare(sample, sound, row), null);
  }
});

test('matching words survive lower volume and silence before the line', () => {
  const response = new Float32Array(sample.length + 2400);
  response.set(sample.map(v => v / 4), 2400);
  const result = speech.compare(sample, response, row);
  assert.equal(speech.tone(result.distance, false), 'close');
  assert.equal(result.words.length, 2);
  assert.ok(result.words[0].start < result.words[1].start);
  assert.ok(result.words[1].end <= response.length / 16000 + 0.03);
});

test('a very different duration asks for another sample rather than grading words', () => {
  assert.equal(speech.tone(1, true), 'practice');
  assert.equal(speech.tone(0.45, false), 'practice');
  assert.equal(speech.tone(0.8, false), 'retryLine');
});
