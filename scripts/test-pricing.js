const assert = require('node:assert/strict')
const fs = require('node:fs')
const vm = require('node:vm')
const context = {document: {querySelector: () => null}}
vm.runInNewContext(fs.readFileSync('assets/lab.js', 'utf8'), context)
assert.ok(Math.abs(context.estimateCost(190327, 1711, 2, 10) - 0.397764) < 1e-10)
assert.ok(Math.abs(context.estimateCost(190327, 1711, 0.06, 0.36) - 0.01203558) < 1e-10)
assert.equal(context.estimateCost(0, 0, 8, 40), 0)
