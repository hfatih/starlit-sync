// Copyright (C) 2026 The Starlit Sync Authors. MPL-2.0.
angular.module('syncthing.core').controller('StarlitReviewController', function ($scope, $http, $translate, $timeout) {
    'use strict';
    var vm = this;
    vm.tab = 'compare';
    vm.search = '';
    vm.form = {};
    vm.board = {items: []};
    vm.states = {open: 'Open', approved: 'Approved', closed: 'Closed', published: 'Saved to release folder'};
    vm.deliveryStates = {
        matched: 'Recipient index matches', pending: 'Unconfirmed files', offline: 'Device offline',
        indexing: 'Waiting for current index', paused: 'Shared folder paused',
        notSharing: 'Folder not shared by recipient', unknown: 'Index unavailable'
    };
    vm.labels = {create: 'Review opened', issue: 'Issue opened', comment: 'Comment', approve: 'Approved',
        hold: 'On hold', close: 'Closed', reopen: 'Reopened', publish: 'Saved to release folder', rollback: 'Revert requested', recover: 'Recovered'};
    vm.sources = function (f) { return f.type !== 'receiveencrypted' && f.filesystemType === 'basic'; };
    vm.inboxes = function (f) { return f.type === 'receiveonly' && f.filesystemType === 'basic'; };
    vm.phases = {checking: 'Checking files', waiting: 'Waiting for complete release', active: 'Ready for launch', disabled: 'Disabled'};
    vm.receiverAction = function (action) {
        if (vm.busy) { return; }
        if (action === 'status') { vm.receiver = null; }
        vm.error = vm.message = '';
        var request = {action: action, folder: vm.inbox, sender: (vm.receiver || {}).sender, confirm: vm.inboxConfirm};
        vm.inboxConfirm = '';
        if (!vm.inbox) { return; }
        vm.busy = true;
        return $http.post(urlbase + '/starlit/receiver', request).then(function (res) {
            vm.receiver = res.data;
            if (vm.receiver.problem) {
                var parts = vm.receiver.problem.split(': ');
                vm.receiver.problem = $translate.instant(parts.shift()) + (parts.length ? ': ' + parts.join(': ') : '');
            }
            if (action === 'retry') { vm.message = 'Check queued. Refresh for the result.'; }
        }, function (err) {
            vm.receiver = null;
            vm.error = $translate.instant(typeof err.data === 'string' ? err.data.trim() : 'Could not load the review.');
        }).finally(function () { vm.busy = false; });
    };
    vm.targets = function (f) { return f.type === 'sendonly' && f.filesystemType === 'basic' && f.id !== vm.test; };
    vm.canBackUp = function () {
        var folder = ($scope.folders || {})[vm.test];
        return folder && (folder.type === 'sendreceive' || folder.type === 'receiveonly');
    };
    vm.ready = function () { return vm.test && vm.live && vm.live !== vm.test; };
    vm.kind = function (f) { return !f.before ? 'Added' : !f.after ? 'Deleted' : 'Modified'; };
    vm.configFile = function (f) { return /\.(cfg|ini|env|conf|toml|yaml|yml|json)$/i.test(f.path); };
    vm.deviceName = function (id) { return ($scope.devices[id] || {}).name || id.slice(0, 7); };
    vm.names = function (item) {
        return (item.recipients || []).filter(function (id) { return id !== $scope.myID; })
            .map(vm.deviceName).join(', ');
    };
    vm.isDelete = function (f) { return !f.after; };
    vm.isConflictCopy = function (f) { return /\.sync-conflict-[^/]*$/i.test(f.path); };
    // Filter only when the input or the backing list changes. Angular only
    // watches the visible page, even for archives with 100,000 entries.
    var chosen, filtered;
    vm.filterFiles = function () {
        var query = (vm.search || '').toLowerCase();
        var files = vm.tab === 'history' ? vm.paths : vm.changes || [];
        filtered = !query ? files : files.filter(function (f) {
            return (typeof f === 'string' ? f : f.path).toLowerCase().indexOf(query) !== -1;
        });
        vm.limit = 100;
        updatePage();
    };
    vm.moreFiles = function () {
        vm.limit += 100;
        updatePage();
    };
    function updatePage() {
        vm.page = filtered.slice(0, vm.limit);
        vm.hasMore = filtered.length > vm.limit;
        updateHidden();
    }
    function updateHidden() {
        vm.hidden = chosen.size;
        if (vm.hidden) {
            vm.page.forEach(function (f) { if (chosen.has(f.path)) { vm.hidden--; } });
        }
    }
    function updateChoice(f) {
        if (vm.tab !== 'compare') { return; }
        var selected = !!(vm.picks[f.path] || vm.lines[f.path]);
        if (chosen.has(f.path) === selected) { return; }
        if (selected) { chosen.set(f.path, f); }
        else { chosen.delete(f.path); }
        vm.selectedBytes += (selected ? 1 : -1) * (f.size + f.oldSize);
        vm.selectedFiles = Array.from(chosen.values());
        updateHidden();
    }
    function fileRequest(f) {
        return vm.lines[f.path] ? angular.extend({}, f, {lines: Array.from(vm.lines[f.path])}) : f;
    }
    function syncChecks(f) {
        if (vm.preview !== f) { return; }
        var selected = vm.lines[f.path];
        vm.edits.forEach(function (edit) { edit.checked = !!vm.picks[f.path] || !!(selected && selected.has(edit.id)); });
        vm.proposal = null;
    }
    vm.whole = function (f, value) {
        vm.confirm = '';
        delete vm.lines[f.path];
        vm.picks[f.path] = value;
        updateChoice(f);
        syncChecks(f);
    };
    vm.toggleLine = function (edit) {
        vm.confirm = '';
        var path = vm.preview.path;
        var selected = vm.lines[path] || new Set();
        // Only expand a whole-file selection on the first deselection.
        if (vm.picks[path]) {
            vm.edits.forEach(function (row) { selected.add(row.id); });
        }
        vm.picks[path] = false;
        if (edit.checked) { selected.add(edit.id); }
        else { selected.delete(edit.id); }
        if (selected.size) { vm.lines[path] = selected; }
        else { delete vm.lines[path]; }
        updateChoice(vm.preview);
        vm.proposal = null;
    };
    vm.previewSelection = function () {
        vm.proposal = null;
        function display(data) {
            vm.proposal = {file: data.file, diff: data.diff || ''};
        }
        if (vm.tab === 'history') {
            return historyCall('preview', restoreArgs(), display);
        }
        call('preview', {files: [fileRequest(vm.preview)]}, display);
    };
    vm.sizeLabel = function () {
        var n = vm.selectedBytes;
        return n < 1024 ? n + ' B' : n < 1048576 ? (n / 1024).toFixed(1) + ' KiB' : (n / 1048576).toFixed(2) + ' MiB';
    };
    function resetFiles() {
        vm.changes = null;
        vm.paths = [];
        chosen = new Map();
        vm.selectedFiles = [];
        vm.selectedBytes = 0;
        filtered = [];
        vm.picks = Object.create(null);
        vm.lines = Object.create(null);
        vm.search = '';
        vm.preview = null;
        vm.edits = [];
        vm.proposal = null;
        vm.diff = vm.confirm = '';
        vm.limit = 100;
        updatePage();
    }
    function setBoard(data) {
        vm.board = data;
        vm.unverified = false;
        vm.uncertain = false;
        vm.pendingItem = data.pending && data.items[data.pending.id - 1];
        vm.uncertainFile = vm.pendingItem && data.pending.inFlight && vm.pendingItem.files[data.pending.completed];
        vm.reverts = Object.create(null);
        data.items.forEach(function (item) {
            if (item.undo && item.state !== 'closed') { vm.reverts[item.undo] = item; }
        });
        vm.requests = data.items.filter(function (i) { return i.files; }).reverse();
        vm.issues = data.items.filter(function (i) { return !i.files; }).reverse();
    }
    function connectionLost(err) {
        return err.status <= 0 || err.status === 408 || err.status >= 500;
    }
    // A lost response says nothing about the outcome of a local write.
    // Retry only a read, with a bounded delay while the listener restarts
    // or the previous operation still holds the review lock.
    var retry, destroyed = false;
    function checkBoard(request, lost) {
        var release = request.action === 'publish' || request.action === 'recover';
        var delays = [700, 1500, 3000, 6000];
        vm.unverified = true;
        if (release && lost) {
            vm.error = '';
            vm.message = 'Checking local release status. The write will not be repeated.';
        }
        function current() {
            return !destroyed && vm.test === request.test && vm.live === request.live;
        }
        function unavailable(err) {
            if (!current()) { return; }
            var busy = err.status === 409 && typeof err.data === 'string' && err.data.indexOf('Another review') === 0;
            if (release && delays.length && (busy || connectionLost(err))) {
                retry = $timeout(read, delays.shift());
                return retry;
            }
            if (err.status === 409 && typeof err.data === 'string') { vm.error = $translate.instant(err.data.trim()); }
            vm.message = 'Refresh to check release status before trying again.';
        }
        function read() {
            if (!current()) { return; }
            return $http.post(urlbase + '/starlit/review', {action: 'list', test: request.test, live: request.live}, {timeout: 5000}).then(function (res) {
                if (!current()) { return; }
                if (!res.data || !Array.isArray(res.data.items)) { return unavailable(res); }
                setBoard(res.data);
                vm.message = '';
                var item = res.data.items[request.id - 1];
                if (res.data.pending || !item) { return; }
                vm.show(item);
                if (request.action === 'comment' && item.history.length === request.revision) { vm.comment = request.note; }
                if (release && lost) {
                    var event = item.history[request.revision];
                    if (event && event.action === 'publish' && item.commit === request.commit) {
                        vm.message = 'Saved in the release folder. Check device sync status for delivery.';
                    } else if (event && event.action === 'recover') {
                        vm.message = 'Previous files restored. Check the review and sync status.';
                    } else {
                        vm.message = 'Check the current review and sync status before continuing.';
                    }
                }
            }, unavailable);
        }
        return read();
    }
    function call(action, args, done, history) {
        if (vm.busy || (vm.unverified && action !== 'list') || !(history ? vm.canBackUp() : vm.ready())) { return; }
        vm.busy = true;
        vm.error = vm.message = '';
        var request = angular.extend({action: action, test: vm.test}, args);
        if (!history) { request.live = vm.live; }
        function failed(err) {
            var message = typeof err.data === 'string' ? err.data.trim() : 'Could not load the review.';
            var parts = message.split(': ');
            vm.error = $translate.instant(parts.shift()) + (parts.length ? ': ' + parts.join(': ') : '');
            vm.confirm = vm.sealConfirm = '';
            vm.uncertain = false;
            vm.deletes = false;
            if (action === 'list') {
                vm.unverified = true;
                vm.message = 'Refresh to check release status before trying again.';
            }
            if (action === 'restore' && connectionLost(err)) {
                resetFiles();
                vm.snapshot = vm.archive = null;
                vm.message = 'Check the test file and refresh backup history before restoring again.';
            }
            if (!history && request.id) {
                if (action === 'publish' || action === 'recover') { resetFiles(); }
                vm.switchTab(vm.tab === 'issues' ? 'issues' : 'reviews');
                return checkBoard(request, connectionLost(err));
            }
        }
        var options = action === 'delivery' ? {timeout: 30000} : {};
        return $http.post(urlbase + '/starlit/' + (history ? 'history' : 'review'), request, options).then(function (res) {
            if (action === 'delivery') {
                if (!res.data || !res.data.delivery || !Array.isArray(res.data.delivery.devices)) { return failed({status: 0}); }
            } else if (!history) {
                if (!res.data || !Array.isArray(res.data.items)) { return failed({status: 0}); }
                setBoard(res.data);
            }
            if (done) { done(res.data); }
            if (res.data.warning) { vm.message = res.data.warning; }
        }, failed).finally(function () { vm.busy = false; });
    }
    vm.switchTab = function (tab) {
        vm.delivery = null;
        if (vm.tab === 'history' || tab === 'history') { resetFiles(); }
        vm.tab = tab;
        vm.item = vm.preview = vm.proposal = null;
        vm.form = {};
        vm.confirm = vm.comment = vm.sealConfirm = '';
        vm.deletes = false;
        vm.archive = vm.snapshot = null;
        vm.fileHistory = '';
        if (tab === 'history') { vm.backups('history'); }
    };
    vm.changePair = function () {
        vm.inbox = vm.inboxConfirm = '';
        vm.receiver = null;
        resetFiles();
        vm.switchTab('compare');
        vm.error = vm.message = vm.prefix = '';
        setBoard({items: []});
        if (vm.ready()) { call('list'); }
    };
    vm.refresh = function () {
        if (!vm.unverified && vm.tab === 'history') { return vm.backups('history'); }
        call('list', {}, function () {
            vm.switchTab(vm.tab);
            resetFiles();
        });
    };
    vm.compare = function () {
        resetFiles();
        call('compare', {prefix: vm.prefix || ''}, function (data) {
            vm.changes = data.files || [];
            vm.filterFiles();
        });
    };
    vm.show = function (item) {
        vm.switchTab(item.files ? 'reviews' : 'issues');
        vm.item = item;
        vm.deleteCount = (item.files || []).filter(vm.isDelete).length;
        vm.configCount = (item.files || []).filter(vm.configFile).length;
    };
    vm.checkDelivery = function () {
        var item = vm.item;
        if (!item || !item.release || vm.busy) { return; }
        vm.delivery = null;
        call('delivery', {id: item.id, commit: item.release, revision: item.history.length}, function (data) {
            if (item === vm.item) { vm.delivery = data.delivery; }
        });
    };
    vm.inspect = function (f) {
        vm.preview = vm.proposal = null;
        if (vm.tab === 'history') {
            vm.confirm = '';
            vm.lines = Object.create(null);
            vm.picks = Object.create(null);
            return historyCall('preview', {commit: vm.snapshot.commit, path: f.path}, function (data) {
                displayPreview(data.file, data);
            });
        }
        var args = vm.item ? {id: vm.item.id, commit: vm.item.commit, revision: vm.item.history.length, path: f.path} : {files: [f]};
        call('preview', args, function (data) { displayPreview(f, data); });
    };
    function displayPreview(f, data) {
        vm.preview = f;
        vm.diff = data.diff || '';
        vm.conflictCopy = !vm.item && vm.isConflictCopy(f);
        vm.edits = vm.conflictCopy ? [] : data.edits || [];
        vm.lineLimit = 100;
        vm.context = false;
        syncChecks(f);
    }
    function historyCall(action, args, done) {
        return call(action, args, done, true);
    }
    vm.backups = function (action, offset, path) {
        resetFiles();
        vm.safetyCopy = '';
        vm.confirm = '';
        vm.snapshot = vm.archive = null;
        vm.offset = offset || 0;
        vm.fileHistory = path || '';
        historyCall(action, {offset: vm.offset, path: vm.fileHistory}, function (data) {
            vm.archive = data;
        });
    };
    vm.browse = function (revision) {
        resetFiles();
        vm.snapshot = revision;
        if (vm.fileHistory) { return vm.inspect({path: vm.fileHistory}); }
        historyCall('browse', {commit: revision.commit}, function (data) {
            vm.paths = data.paths || [];
            vm.filterFiles();
        });
    };
    function restoreArgs() {
        var f = vm.preview;
        return {commit: vm.snapshot.commit, path: f.path, before: f.before, lines: vm.lines[f.path] && Array.from(vm.lines[f.path]),
            whole: !!vm.picks[f.path], confirm: vm.confirm};
    }
    vm.restore = function () {
        historyCall('restore', restoreArgs(), function (data) {
            resetFiles();
            vm.snapshot = vm.archive = null;
            vm.message = data.problem || 'Restored to the test folder. Release files are unchanged.';
            vm.safetyCopy = data.safetyCopy;
        });
    };
    vm.create = function (issue) {
        var args = {title: vm.form.title, note: vm.form.note || '', issue: vm.form.issue || 0};
        if (!issue) { args.files = vm.selectedFiles.map(fileRequest); }
        call(issue ? 'issue' : 'create', args, function (data) {
            resetFiles();
            vm.show(data.items[data.items.length - 1]);
        });
    };
    vm.act = function (action) {
        var item = action === 'recover' ? vm.pendingItem : vm.item;
        if (!item) { return; }
        var commit = action === 'recover' ? vm.board.pending.next : item.commit;
        if (action === 'seal') { commit = item.release; }
        call(action, {id: item.id, commit: commit, revision: item.history.length,
            attempt: action === 'recover' ? vm.board.pending.attempt : undefined,
            uncertain: action === 'recover' && vm.uncertain && vm.uncertainFile ? vm.uncertainFile.path : undefined,
            note: vm.comment || '', confirm: (action === 'seal' ? vm.sealConfirm : vm.confirm) || '', deletes: !!vm.deletes}, function (data) {
            if (action === 'publish' || action === 'recover') { resetFiles(); }
            vm.show(data.items[action === 'rollback' ? data.items.length - 1 : item.id - 1]);
            if (action === 'publish') { vm.message = 'Saved in the release folder. Check device sync status for delivery.'; }
            if (action === 'seal') { vm.message = 'Release manifest saved. Check activation on the receiver.'; }
            if (action === 'recover') { vm.message = 'Previous files restored. The review needs a new approval.'; }
        });
    };
    resetFiles();
    // A new visit always requires fresh confirmation before any release.
    var modal = $('#localReview');
    function clearConfirmation() {
        $scope.$evalAsync(function () {
            vm.preview = null;
            vm.diff = vm.confirm = vm.sealConfirm = vm.inboxConfirm = '';
            vm.inbox = '';
            vm.receiver = null;
            vm.safetyCopy = '';
            vm.deletes = false;
            vm.uncertain = false;
            if ((vm.ready() || vm.tab === 'history') && !vm.busy) { vm.refresh(); }
        });
    }
    function keepOpen(e) { if (vm.busy) { e.preventDefault(); } }
    modal.on('show.bs.modal', clearConfirmation).on('hide.bs.modal', keepOpen);
    $scope.$on('$destroy', function () {
        destroyed = true;
        if (retry) { $timeout.cancel(retry); }
        modal.off('show.bs.modal', clearConfirmation).off('hide.bs.modal', keepOpen);
    });
});

// Content comes from synced files. Only create text nodes, never parse HTML.
angular.module('syncthing.core').directive('starlitDiff', function () {
    return function (scope, element, attrs) {
        scope.$watch(attrs.starlitDiff, function (text) {
            element.empty();
            if (!text) { return; }
            var lines = text.split('\n', 3001);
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
        });
    };
});
