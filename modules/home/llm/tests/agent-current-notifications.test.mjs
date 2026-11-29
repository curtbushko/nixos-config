import test from 'node:test';
import assert from 'node:assert/strict';
import notifications from '../agent-contracts/notifications.mjs';

function fixture(role = 'skill', options = {}) {
  const handlers = new Map();
  const sent = [];
  let wake = 0;
  let change;
  let closed = 0;
  let terminal = false;
  const pi = {
    on: (name, handler) => handlers.set(name, handler),
    sendUserMessage: (text, options) => sent.push({ text, options }),
  };
  notifications(pi, {
    contextFile: '/state/role/context.json',
    read: (path) => JSON.stringify(path.endsWith('context.json')
      ? (options.context ?? { role, runID: 'current', retention: 'current' })
      : { workflow: { runID: Object.hasOwn(options, 'stateRun') ? options.stateRun : 'current', state: terminal ? 'completed' : 'in-progress' } }),
    stat: () => ({ mtimeMs: wake }),
    watch: (_path, cb) => { change = cb; return { close: () => closed++, on: () => {} }; },
  });
  handlers.get('session_start')();
  return {
    handlers, sent,
    wake: () => { wake++; change(); },
    terminal: () => { terminal = true; },
    closed: () => closed,
  };
}
for (const role of ['skill', 'coordinator']) {
  test(`${role}: current wake changes coalesce and rearm without a new session`, () => {
    const f = fixture(role);
    f.wake();
    f.wake();
    assert.equal(f.sent.length, 1);
    assert.equal(f.sent[0].options.deliverAs, 'followUp');
    f.handlers.get('message_start')({ message: { role: 'user', content: [{ type: 'text', text: f.sent[0].text }] } });
    f.wake();
    assert.equal(f.sent.length, 2);
    f.handlers.get('session_shutdown')();
    assert.equal(f.closed(), 1);
  });
  test(`${role}: unrelated messages cannot acknowledge a queued wake`, () => {
    const f = fixture(role);
    f.wake();
    for (const message of [
      { role: 'assistant', content: [{ type: 'text', text: f.sent[0].text }] },
      { role: 'user', content: [{ type: 'text', text: 'unrelated' }] },
      { role: 'user', content: [{ type: 'text', text: f.sent[0].text }, { type: 'text', text: 'extra' }] },
    ]) {
      f.handlers.get('message_start')({ message });
      f.wake();
      assert.equal(f.sent.length, 1);
    }
    f.handlers.get('message_start')({ message: { role: 'user', content: [{ type: 'text', text: f.sent[0].text }] } });
    f.wake();
    assert.equal(f.sent.length, 2);
    f.handlers.get('session_shutdown')();
  });
  for (const runID of [undefined, null, '', ' ', 42, true, [], {}, '-leading', 'bad/id', 'bad\n', 'a'.repeat(81)]) {
    test(`${role}: invalid context identity stays inactive: ${JSON.stringify(runID)}`, () => {
      const f = fixture(role, { context: { role, retention: 'current', runID }, stateRun: runID });
      f.terminal();
      let stopped = 0;
      f.handlers.get('agent_before_settle')({}, { shutdown: () => stopped++ });
      assert.equal(stopped, 0);
      assert.equal(f.sent.length, 0);
      f.handlers.get('session_shutdown')();
      assert.equal(f.closed(), 0);
    });
    test(`${role}: invalid state identity cannot shut down: ${JSON.stringify(runID)}`, () => {
      const f = fixture(role, { stateRun: runID });
      f.terminal();
      let stopped = 0;
      f.handlers.get('agent_before_settle')({}, { shutdown: () => stopped++ });
      assert.equal(stopped, 0);
      f.wake();
      assert.equal(f.sent.length, 1);
      f.handlers.get('session_shutdown')();
    });
  }
  for (const runID of ['A', '0._-run', 'a'.repeat(80)]) {
    test(`${role}: valid boundary identity can complete: ${runID}`, () => {
      const f = fixture(role, { context: { role, retention: 'current', runID }, stateRun: runID });
      f.terminal();
      let stopped = 0;
      f.handlers.get('agent_before_settle')({}, { shutdown: () => stopped++ });
      assert.equal(stopped, 1);
      f.handlers.get('session_shutdown')();
      assert.equal(f.closed(), 1);
    });
  }
  test(`${role}: wrong-run terminal state cannot shut down`, () => {
    const f = fixture(role, { stateRun: 'old' });
    f.terminal();
    let stopped = 0;
    f.handlers.get('agent_before_settle')({}, { shutdown: () => stopped++ });
    assert.equal(stopped, 0);
    f.handlers.get('session_shutdown')();
  });
  test(`${role}: only matching current completion shuts down`, () => {
    const f = fixture(role);
    let stopped = 0;
    const ctx = { shutdown: () => stopped++ };
    f.handlers.get('agent_before_settle')({}, ctx);
    assert.equal(stopped, 0);
    f.terminal();
    f.handlers.get('agent_before_settle')({}, ctx);
    assert.equal(stopped, 1);
    f.handlers.get('session_shutdown')();
    assert.equal(f.closed(), 1);
  });
}
for (const context of [{}, { role: 'dispatcher', retention: 'current' }, { role: 'skill', retention: 'history' }]) {
  test(`invalid context stays inactive: ${JSON.stringify(context)}`, () => {
    const f = fixture('skill', { context });
    let stopped = 0;
    f.terminal();
    f.handlers.get('agent_before_settle')({}, { shutdown: () => stopped++ });
    assert.equal(stopped, 0);
    assert.equal(f.sent.length, 0);
    f.handlers.get('session_shutdown')();
    assert.equal(f.closed(), 0);
  });
}
