const test = require('node:test');
const assert = require('node:assert/strict');
const controls = require('../gui/default/syncthing/core/starlitControls.js');

test('presets use explicit KiB/s and preserve unrelated options', () => {
    const options = { maxRecvKbps: 3, maxSendKbps: 4, globalAnnounceEnabled: false, limitBandwidthInLan: true, secret: 'unchanged' };
    assert.equal(controls.applyBandwidth(options, 'balanced'), true);
    assert.deepEqual(options, { maxRecvKbps: 2048, maxSendKbps: 512, globalAnnounceEnabled: false, limitBandwidthInLan: true, secret: 'unchanged' });
    assert.equal(controls.bandwidthProfile(options), 'balanced');
    controls.applyBandwidth(options, 'mobile');
    assert.equal(options.maxRecvKbps, 512);
    assert.equal(options.maxSendKbps, 128);
    controls.applyBandwidth(options, 'unlimited');
    assert.equal(options.maxRecvKbps, 0);
    assert.equal(options.maxSendKbps, 0);
});

test('unknown and prototype property names cannot change the config', () => {
    for (const name of ['custom', 'toString', '__proto__', '', undefined]) {
        const options = { maxRecvKbps: 123, maxSendKbps: 456 };
        assert.equal(controls.applyBandwidth(options, name), false);
        assert.deepEqual(options, { maxRecvKbps: 123, maxSendKbps: 456 });
    }
});

test('asymmetric and fractional custom limits stay custom without rounding', () => {
    for (const pair of [[0, 512], [2048, 0], [0.5, 1.25], [2048, 513]]) {
        const options = { maxRecvKbps: pair[0], maxSendKbps: pair[1] };
        assert.equal(controls.bandwidthProfile(options), 'custom');
        assert.deepEqual([options.maxRecvKbps, options.maxSendKbps], pair);
    }
    assert.equal(controls.bandwidthProfile({ maxRecvKbps: 0, maxSendKbps: 0 }), 'unlimited');
});

test('hidden settings tolerate the model before it has been opened', () => {
    assert.equal(controls.bandwidthProfile(undefined), 'custom');
    assert.equal(controls.applyBandwidth(undefined, 'balanced'), false);
});

test('bandwidth accepts only non-negative safe integers supported by the API', () => {
    for (const value of [0, 1, 123, 2048, Number.MAX_SAFE_INTEGER]) {
        assert.equal(controls.validBandwidth(value), true);
    }
    for (const value of [-1, 1.5, NaN, Infinity, '2', null, undefined, Number.MAX_SAFE_INTEGER + 1]) {
        assert.equal(controls.validBandwidth(value), false);
    }
});
