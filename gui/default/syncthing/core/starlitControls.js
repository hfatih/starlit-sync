// Copyright (C) 2026 The Starlit Sync Authors.
// This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0.
(function () {
    'use strict';

    var presets = {
        unlimited: [0, 0],
        balanced: [2048, 512],
        mobile: [512, 128]
    };

    function applyBandwidth(options, name) {
        if (!options || !Object.prototype.hasOwnProperty.call(presets, name)) {
            return false;
        }
        options.maxRecvKbps = presets[name][0];
        options.maxSendKbps = presets[name][1];
        return true;
    }

    function bandwidthProfile(options) {
        if (!options) { return 'custom'; }
        return Object.keys(presets).filter(function (name) {
            return options.maxRecvKbps === presets[name][0] && options.maxSendKbps === presets[name][1];
        })[0] || 'custom';
    }

    function validBandwidth(value) {
        return Number.isSafeInteger(value) && value >= 0;
    }

    if (typeof module !== 'undefined' && module.exports) {
        module.exports = { applyBandwidth: applyBandwidth, bandwidthProfile: bandwidthProfile, validBandwidth: validBandwidth };
        return;
    }

    angular.module('syncthing.core').directive('starlitInteger', function () {
        return {
            restrict: 'A',
            require: 'ngModel',
            link: function (scope, element, attrs, model) {
                model.$validators.starlitInteger = function (value) {
                    return model.$isEmpty(value) || validBandwidth(value);
                };
            }
        };
    }).directive('starlitBandwidth', function () {
        return {
            restrict: 'E',
            scope: { options: '=' },
            templateUrl: 'syncthing/settings/starlitBandwidthView.html',
            link: function (scope) {
                scope.apply = function (name) { applyBandwidth(scope.options, name); };
                scope.profile = function () { return bandwidthProfile(scope.options); };
            }
        };
    }).directive('starlitFolderMode', function () {
        return {
            restrict: 'E',
            scope: { folder: '=', onChange: '&' },
            templateUrl: 'syncthing/folder/starlitFolderModeView.html'
        };
    });
}());
