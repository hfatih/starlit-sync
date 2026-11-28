const test = require('node:test');
const assert = require('node:assert/strict');
const files = require('../gui/default/syncthing/core/starlitFiles.js');

test('selected exclusions preserve user rules and their order, and can be undone', () => {
    const original = '// user rules\n!keep.txt\n*.tmp\n';
    const selected = files.select(original, 'nested/cache', true, false);
    assert.ok(selected.indexOf('/nested/cache') < selected.indexOf('!keep.txt'));
    assert.equal(files.state(selected, 'nested/cache', false), 'selected');
    assert.equal(files.state(selected, 'nested/cache/deep.txt', false), 'parent');
    assert.equal(files.state(selected, 'cache', false), 'none');
    assert.equal(files.select(selected, 'nested/cache', false, false), original);
    assert.equal(files.select(selected, 'nested/cache', true, false), selected);
});
test('literal globs and custom escape directives never become broad patterns', () => {
    assert.equal(files.pattern('notes/[draft]*?.txt', '', false), '/notes/\\[draft\\]\\*\\?.txt');
    assert.equal(files.pattern('a|b.txt', '', true), '/a||b.txt');
    const original = '// intro\n#escape=|\n!keep\n*.log';
    const selected = files.select(original, 'a[b].txt', true, false);
    assert.ok(selected.indexOf('#escape=|') < selected.indexOf('/a|[b|].txt'));
    assert.equal(files.select(selected, 'a[b].txt', false, false), original);
});
test('unsafe or unrepresentable names and ambiguous blocks fail without changing rules', () => {
    for (const name of ['', '.', '..', '../secret', '/root', 'a\\b', 'a\nb', 'a\rb', 'tail ', 'a//b']) {
        assert.throws(() => files.select('*.tmp', name, true, false));
    }
    assert.throws(() => files.select(files.START + '\n/custom', 'a', true, false));
});

test('a parent selection takes display precedence over a direct child selection', () => {
    let rules=files.select('', 'nested/child.txt', true, false);
    rules=files.select(rules,'nested',true,false);
    assert.equal(files.state(rules,'nested/child.txt',false),'parent');
    rules=files.select(rules,'nested',false,false);
    assert.equal(files.state(rules,'nested/child.txt',false),'selected');
});
test('hand-edited managed blocks require advanced editing rather than rewriting them', () => {
    for (const rule of ['!keep','*.txt','/broad*','// manual note','#include extra','/a/../b']) {
        assert.throws(()=>files.select(files.START+'\n'+rule+'\n'+files.END,'new',true,false));
    }
});

test('one compiled selection model serves a large directory and ancestor lookups', () => {
    const rules=files.START+'\n'+Array.from({length:1000},(_,i)=>'/item-'+i).join('\n')+'\n'+files.END;
    const model=files.compile(rules,false);
    for(let i=0;i<1000;i++) {
        assert.equal(model.state('item-'+i),'selected');
        assert.equal(model.state('item-'+i+'/child.txt'),'parent');
        assert.equal(model.state('other-'+i),'none');
    }
    assert.throws(()=>files.compile(files.START+'\n*.tmp\n'+files.END,false));
});

test('duplicate managed paths require advanced editing', () => {
 assert.throws(()=>files.compile(files.START+'\n/same\n/same\n'+files.END,false));
});
