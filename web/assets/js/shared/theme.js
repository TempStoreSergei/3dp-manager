/* shared/theme.js - Theme management (FSD: shared layer) */
function createThemeSwitcher() {
  var isDarkTheme = localStorage.getItem('dark-mode') === 'true';
  var theme = isDarkTheme ? 'dark' : 'light';
  document.querySelector('body').setAttribute('class', theme);
  return {
    isDarkTheme: isDarkTheme,
    get currentTheme() { return this.isDarkTheme ? 'dark' : 'light'; },
    animationsOff: function() {},
    toggleTheme: function() {
      this.isDarkTheme = !this.isDarkTheme;
      localStorage.setItem('dark-mode', this.isDarkTheme);
      document.querySelector('body').setAttribute('class', this.isDarkTheme ? 'dark' : 'light');
      var msgEl = document.getElementById('message');
      if (msgEl) msgEl.className = this.currentTheme;
    }
  };
}
var themeSwitcher = createThemeSwitcher();
