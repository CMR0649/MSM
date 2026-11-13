(function () {
  try {
    var mode = localStorage.getItem('msm-theme') || 'system';
    var dark =
      mode === 'dark' ||
      (mode === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    document.documentElement.dataset.accent = localStorage.getItem('msm-accent') || 'green';
  } catch (e) {
    document.documentElement.dataset.theme = 'light';
    document.documentElement.dataset.accent = 'green';
  }
})();

