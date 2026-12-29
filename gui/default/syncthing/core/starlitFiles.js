// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
(function () {
    'use strict';
    var START = '// Starlit Sync: selected exclusions';
    var END = '// Starlit Sync: end selected exclusions';
    function block(text, windows) {
        var lines = text.split('\n'), start = lines.indexOf(START), end = lines.indexOf(END);
        if ((start < 0) !== (end < 0) || (start >= 0 && (end <= start || lines.lastIndexOf(START) !== start || lines.lastIndexOf(END) !== end))) {
            throw new Error('Invalid selection block');
        }
        var selected = start < 0 ? [] : lines.slice(start + 1, end);
        var esc = escapeChar(text, windows);
        if (new Set(selected).size !== selected.length) { throw new Error('Duplicate selection paths'); }
        selected.forEach(function (line) {
            if (line[0] !== '/') { throw new Error('Edited selection block'); }
            var path = '', chars = Array.from(line.slice(1));
            for (var i = 0; i < chars.length; i++) {
                if (chars[i] === esc) {
                    if (++i === chars.length) { throw new Error('Invalid escape'); }
                } else if ('*?[]{}\\'.indexOf(chars[i]) >= 0) { throw new Error('Pattern in selection block'); }
                path += chars[i];
            }
            if (literalPattern(path, esc) !== line) { throw new Error('Edited selection block'); }
        });
        return { lines: lines, start: start, end: end, selected: selected };
    }
    function escapeChar(text, windows) {
        var directive = text.split('\n').filter(function (line) { return /^#escape\s*=/.test(line.trim()); })[0];
        var value = directive ? directive.slice(directive.indexOf('=') + 1).trim() : (windows ? '|' : '\\');
        if (Array.from(value).length !== 1 || value === '/') { throw new Error('Unsupported escape directive'); }
        return value;
    }
    function literalPattern(path, esc) {
        if (!path || /[\\\r\n]/.test(path) || path.split('/').some(function (p) { return !p || p === '.' || p === '..' || p.trim() !== p; })) {
            throw new Error('Use advanced patterns for this name');
        }
        return '/' + Array.from(path).map(function (char) {
            return '*?[]{}\\'.indexOf(char) >= 0 || char === esc ? esc + char : char;
        }).join('');
    }
    function pattern(path, text, windows) {
        return literalPattern(path, escapeChar(text, windows));
    }
    function compile(text, windows) {
        var selected = new Set(block(text, windows).selected), esc = escapeChar(text, windows);
        return { state: function (path) {
            var own = literalPattern(path, esc), parts = path.split('/');
            while (parts.length > 1) {
                parts.pop();
                if (selected.has(literalPattern(parts.join('/'), esc))) { return 'parent'; }
            }
            return selected.has(own) ? 'selected' : 'none';
        } };
    }
    function state(text, path, windows) {
        return compile(text, windows).state(path);
    }
    function select(text, path, excluded, windows) {
        var data = block(text, windows), value = pattern(path, text, windows), selected = data.selected.slice();
        var index = selected.indexOf(value);
        if (excluded && index < 0) { selected.push(value); }
        if (!excluded && index >= 0) { selected.splice(index, 1); }
        if (data.start >= 0) { data.lines.splice(data.start, data.end - data.start + 1); }
        if (selected.length) {
            var position = data.start >= 0 ? data.start : 0;
            data.lines.forEach(function (line, i) { if (/^#escape\s*=/.test(line.trim())) { position = Math.max(position, i + 1); } });
            data.lines.splice.apply(data.lines, [position, 0, START].concat(selected, [END]));
        }
        return data.lines.join('\n');
    }
    if (typeof module !== 'undefined' && module.exports) {
        module.exports = { START: START, END: END, pattern: pattern, compile: compile, state: state, select: select };
        return;
    }
    angular.module('syncthing.core').directive('starlitFiles', function ($http, $q) {
        return {
            restrict: 'E',
            scope: { folder: '=', ignores: '=', windows: '=' },
            templateUrl: 'syncthing/folder/starlitFilesView.html',
            link: function (scope) {
                var request = 0, cancel, selectionText, selectionPath, selectionWindows, selectionModel, selectionCache = Object.create(null);
                scope.source = 'local'; scope.path = ''; scope.entries = [];
                scope.fullPath = function (entry) { return (scope.path ? scope.path + '/' : '') + entry.name; };
                scope.selection = function (entry) {
                    if (selectionText !== scope.ignores.text || selectionWindows !== scope.windows || !selectionModel) {
                        selectionText = scope.ignores.text; selectionWindows = scope.windows;
                        selectionCache = Object.create(null); scope.selectionError = false;
                        try { selectionModel = compile(scope.ignores.text || '', scope.windows); }
                        catch (e) { selectionModel = { state: function () { return 'unsupported'; } }; scope.selectionError = true; }
                    }
                    if (selectionPath !== scope.path) {
                        selectionPath = scope.path; selectionCache = Object.create(null);
                    }
                    if (!Object.prototype.hasOwnProperty.call(selectionCache, entry.name)) {
                        try { selectionCache[entry.name] = selectionModel.state(scope.fullPath(entry)); }
                        catch (e) { selectionCache[entry.name] = 'unsupported'; scope.selectionError = true; }
                    }
                    return selectionCache[entry.name];
                };
                scope.toggle = function (entry) {
                    try { scope.ignores.text = select(scope.ignores.text || '', scope.fullPath(entry), scope.selection(entry) !== 'selected', scope.windows); }
                    catch (e) { scope.selectionError = true; }
                };
                scope.go = function (path) {
                    var token = ++request;
                    if (cancel) { cancel.resolve(); }
                    cancel = $q.defer();
                    scope.truncated = false;
                    scope.path = path; scope.loading = true; scope.error = false; scope.entries = [];
                    scope.crumbs = [];
                    if (path) { path.split('/').forEach(function (name, i, parts) { scope.crumbs.push({ name: name, path: parts.slice(0, i + 1).join('/') }); }); }
                    var endpoint = scope.source === 'local' ? urlbase + '/starlit/files' : urlbase + '/db/browse';
                    $http.get(endpoint, { timeout: cancel.promise, params: { folder: scope.folder.id, prefix: path, levels: 0 } }).then(function (response) {
                        if (token !== request) { return; }
                        var data = response.data;
                        var entries = scope.source === 'local' ? data.entries : (data || []);
                        scope.truncated = !!(data && data.truncated) || entries.length > 1000;
                        scope.entries = scope.source === 'local' ? entries : entries.slice(0, 1000).map(function (entry) {
                            return { name: entry.name, size: entry.size, type: entry.type.toLowerCase().replace(/^file_info_type_/, '') };
                        });
                    }, function () { if (token === request) { scope.error = true; } }).finally(function () {
                        if (token === request) { scope.loading = false; cancel = null; }
                    });
                };
                scope.choose = function (source) { scope.source = source; scope.go(''); };
                scope.$watch('folder.id', function (id) { if (id) { scope.choose('local'); } });
                scope.$on('$destroy', function () { request++; if (cancel) { cancel.resolve(); } });
            }
        };
    });
}());
