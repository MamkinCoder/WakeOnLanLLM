const assert = require('node:assert/strict')
const fs = require('node:fs')
const vm = require('node:vm')
const context = {document: {querySelector: () => null}}
vm.runInNewContext(fs.readFileSync('assets/lab.js', 'utf8'), context)
assert.ok(Math.abs(context.estimateCost(190327, 1711, 2, 10) - 0.397764) < 1e-10)
assert.ok(Math.abs(context.estimateCost(190327, 1711, 0.06, 0.36) - 0.01203558) < 1e-10)
assert.equal(context.estimateCost(0, 0, 8, 40), 0)

const grok = {inputPrice: '2', outputPrice: '6', longInputPrice: '4', longOutputPrice: '12', longThreshold: '199999'}
assert.equal(context.estimateRange(100, 10, grok, 199999).high, null)
assert.equal(context.estimateRange(100, 10, grok, 200000).high, 0.00052)
const deepseek = {inputPrice: '0.15', outputPrice: '0.6', longInputPrice: '0.3', longOutputPrice: '1.2', rangeAlways: 'true'}
assert.ok(context.estimateRange(100, 10, deepseek, 0).high > context.estimateRange(100, 10, deepseek, 0).low)
