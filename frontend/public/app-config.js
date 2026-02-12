(function () {
  var stored = localStorage.getItem('API_BASE');
  var base = stored && stored.trim() ? stored.trim() : window.location.origin;
  window.__API_BASE__ = base;
  window.__getApiBase = function () { return window.__API_BASE__; };
  window.__setApiBase = function (next) {
    if (typeof next !== 'string') return;
    var v = next.trim();
    if (!v) return;
    localStorage.setItem('API_BASE', v);
    window.__API_BASE__ = v;
    if (window.config) {
      window.config.serverUrl = v.replace(/\/+$/, '') + '/api';
    }
  };
})();
