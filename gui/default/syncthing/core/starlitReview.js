// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
angular.module('syncthing.core').controller('StarlitReviewController', function ($scope, $http, $translate) {
    'use strict';
    var vm = this;
    vm.tab = 'compare';
    vm.search = '';
    vm.form = {};
    vm.board = {items: []};
    vm.states = {open: 'Open', approved: 'Approved', closed: 'Closed', published: 'Published'};
    vm.labels = {create: 'Review opened', issue: 'Issue opened', comment: 'Comment', approve: 'Approved',
        hold: 'On hold', close: 'Closed', reopen: 'Reopened', publish: 'Published', rollback: 'Revert requested', recover: 'Recovered'};
    vm.sources = function (f) { return f.type !== 'receiveencrypted' && f.filesystemType === 'basic'; };
    vm.targets = function (f) { return f.type === 'sendonly' && f.filesystemType === 'basic' && f.id !== vm.test; };
    vm.ready = function () { return vm.test && vm.live && vm.live !== vm.test; };
    vm.kind = function (f) { return !f.before ? 'Added' : !f.after ? 'Deleted' : 'Modified'; };
    vm.configFile = function (f) { return /\.(cfg|ini|env|conf|toml|yaml|yml|json)$/i.test(f.path); };
    vm.names = function (item) {
        return (item.recipients || []).filter(function (id) { return id !== $scope.myID; })
            .map(function (id) { return ($scope.devices[id] || {}).name || id.slice(0, 7); }).join(', ');
    };
    vm.isDelete = function (f) { return !f.after; };
    vm.visible = function (f) { return f.path.toLowerCase().indexOf((vm.search || '').toLowerCase()) !== -1; };
    vm.selected = function () {
        return (vm.changes || []).filter(function (f) { return vm.picks[f.path] || vm.lines[f.path]; });
    };
    function fileRequest(f) {
        return vm.lines[f.path] ? angular.extend({}, f, {lines: vm.lines[f.path]}) : f;
    }
    function syncChecks(f) {
        if (vm.preview !== f) { return; }
        var selected = new Set(vm.lines[f.path]);
        vm.edits.forEach(function (edit) { edit.checked = !!vm.picks[f.path] || selected.has(edit.id); });
        vm.proposed = '';
    }
    vm.whole = function (f, value) {
        delete vm.lines[f.path];
        vm.picks[f.path] = value;
        syncChecks(f);
    };
    vm.toggleLine = function () {
        var path = vm.preview.path;
        vm.picks[path] = false;
        var selected = vm.edits.filter(function (e) { return e.checked; }).map(function (e) { return e.id; });
        if (selected.length) { vm.lines[path] = selected; }
        else { delete vm.lines[path]; }
        vm.proposed = '';
    };
    vm.previewSelection = function () {
        call('preview', {files: [fileRequest(vm.preview)]}, function (data) { vm.proposed = data.diff; });
    };
    vm.selectionSize = function () {
        return vm.selected().reduce(function (n, f) { return n + f.size + f.oldSize; }, 0);
    };
    vm.sizeLabel = function () {
        var n = vm.selectionSize();
        return n < 1024 ? n + ' B' : n < 1048576 ? (n / 1024).toFixed(1) + ' KiB' : (n / 1048576).toFixed(2) + ' MiB';
    };
    function resetFiles() {
        vm.changes = null;
        vm.picks = Object.create(null);
        vm.lines = Object.create(null);
        vm.search = '';
        vm.preview = null;
        vm.limit = 100;
    }
    function setBoard(data) {
        vm.board = data;
        vm.requests = data.items.filter(function (i) { return i.files; }).reverse();
        vm.issues = data.items.filter(function (i) { return !i.files; }).reverse();
    }
    function call(action, args, done) {
        if (vm.busy || !vm.ready()) { return; }
        vm.busy = true;
        vm.error = vm.message = '';
        var request = angular.extend({action: action, test: vm.test, live: vm.live}, args);
        return $http.post(urlbase + '/starlit/review', request).then(function (res) {
            setBoard(res.data);
            if (done) { done(res.data); }
            if (res.data.warning) { vm.message = res.data.warning; }
        }, function (err) {
            var message = typeof err.data === 'string' ? err.data.trim() : 'Could not load the review.';
            var parts = message.split(': ');
            vm.error = $translate.instant(parts.shift()) + (parts.length ? ': ' + parts.join(': ') : '');
            vm.confirm = '';
            vm.deletes = false;
        }).finally(function () { vm.busy = false; });
    }
    vm.switchTab = function (tab) {
        vm.tab = tab;
        vm.item = vm.preview = null;
        vm.form = {};
        vm.confirm = vm.comment = '';
        vm.deletes = false;
    };
    vm.changePair = function () {
        resetFiles();
        vm.switchTab('compare');
        vm.error = vm.message = vm.prefix = '';
        setBoard({items: []});
        if (vm.ready()) { call('list'); }
    };
    vm.refresh = function () {
        call('list', {}, function () {
            vm.switchTab(vm.tab);
            resetFiles();
        });
    };
    vm.compare = function () {
        resetFiles();
        call('compare', {prefix: vm.prefix || ''}, function (data) {
            vm.changes = data.files || [];
        });
    };
    vm.show = function (item) {
        vm.switchTab(item.files ? 'reviews' : 'issues');
        vm.item = item;
        vm.needsDelete = (item.files || []).some(vm.isDelete);
        vm.configCount = (item.files || []).filter(vm.configFile).length;
    };
    vm.inspect = function (f) {
        vm.preview = null;
        var args = vm.item ? {id: vm.item.id, path: f.path} : {files: [f]};
        call('preview', args, function (data) {
            vm.preview = f;
            vm.diff = data.diff || '';
            vm.edits = data.edits || [];
            vm.lineLimit = 100;
            vm.context = false;
            syncChecks(f);
        });
    };
    vm.create = function (issue) {
        var args = {title: vm.form.title, note: vm.form.note || '', issue: vm.form.issue || 0};
        if (!issue) { args.files = vm.selected().map(fileRequest); }
        call(issue ? 'issue' : 'create', args, function (data) {
            resetFiles();
            vm.show(data.items[data.items.length - 1]);
        });
    };
    vm.act = function (action) {
        var id = vm.item ? vm.item.id : vm.board.pending.id;
        call(action, {id: id, note: vm.comment || '', confirm: vm.confirm || '', deletes: !!vm.deletes}, function (data) {
            if (action === 'publish' || action === 'recover') { resetFiles(); }
            vm.show(data.items[action === 'rollback' ? data.items.length - 1 : id - 1]);
            if (action === 'publish') { vm.message = 'Saved in the release folder. Check device sync status for delivery.'; }
        });
    };
    resetFiles();
    // A new visit always requires fresh confirmation before any release.
    var modal = $('#localReview');
    function clearConfirmation() {
        $scope.$evalAsync(function () {
            vm.preview = null;
            vm.diff = vm.confirm = '';
            vm.deletes = false;
            if (vm.ready() && !vm.busy) { vm.refresh(); }
        });
    }
    function keepOpen(e) { if (vm.busy) { e.preventDefault(); } }
    modal.on('show.bs.modal', clearConfirmation).on('hide.bs.modal', keepOpen);
    $scope.$on('$destroy', function () {
        modal.off('show.bs.modal', clearConfirmation).off('hide.bs.modal', keepOpen);
    });
});

// Content comes from synced files. Only create text nodes, never parse HTML.
angular.module('syncthing.core').directive('starlitDiff', function () {
    return function (scope, element, attrs) {
        var text = scope.$eval(attrs.starlitDiff);
        var lines = text.split('\n');
        if (lines.length > 3000) { element.text(text); return; }
        var group, last;
        lines.forEach(function (line) {
            var style = {'+': 'plus', '-': 'minus', '@': 'hunk'}[line[0]] || '';
            if (style !== last) {
                group = document.createElement('span');
                group.className = style;
                element[0].appendChild(group);
                last = style;
            }
            group.appendChild(document.createTextNode(line + '\n'));
        });
    };
});
