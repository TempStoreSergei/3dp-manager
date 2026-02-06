/* app.js - Application shell (FSD: app layer)
 *
 * Feature-Sliced Design structure:
 *   shared/  - theme, http, clipboard, utils (cross-cutting)
 *   features/ - dashboard, subscriptions, domains, tunnels, settings
 *   app.js   - composition root
 */

new Vue({
  el: '#app',
  delimiters: ['[[', ']]'],
  data: function() {
    /* Merge data from all features */
    var base = {
      themeSwitcher: themeSwitcher,
      sidebarCollapsed: JSON.parse(localStorage.getItem(SIDEBAR_COLLAPSED_KEY)) || false,
      drawerVisible: false,
      currentPage: 'dashboard',
      loading: false,
      creating: false
    };
    var features = [dashboardFeature, subscriptionsFeature, domainsFeature, tunnelsFeature, settingsFeature, terminalFeature];
    for (var i = 0; i < features.length; i++) {
      var featureData = features[i].data();
      for (var key in featureData) {
        base[key] = featureData[key];
      }
    }
    return base;
  },
  mounted: function() {
    if (!localStorage.getItem('token')) {
      window.location.href = '/login';
      return;
    }
    this.$message.config({
      getContainer: function() { return document.getElementById('message'); }
    });
    document.getElementById('message').className = themeSwitcher.currentTheme;
    this.loadStats();
    this.loadSubscriptions();
    this.loadTunnels();
    this.loadSettings();
  },
  methods: Object.assign(
    {},
    dashboardFeature.methods,
    subscriptionsFeature.methods,
    domainsFeature.methods,
    tunnelsFeature.methods,
    settingsFeature.methods,
    terminalFeature.methods,
    {
      navigateTo: function(key) {
        if (key === 'logout') {
          this.logout();
          return;
        }
        if (this.currentPage === 'terminal' && key !== 'terminal') {
          this.disconnectTerminal();
        }
        this.currentPage = key;
        this.drawerVisible = false;
        if (key === 'dashboard') this.loadStats();
        else if (key === 'subscriptions') this.loadSubscriptions();
        else if (key === 'domains') this.loadDomains();
        else if (key === 'tunnels') this.loadTunnels();
        else if (key === 'settings') this.loadSettings();
        else if (key === 'terminal') this.loadTunnels();
      },
      onSidebarCollapse: function(collapsed, type) {
        if (type === 'clickTrigger') {
          localStorage.setItem(SIDEBAR_COLLAPSED_KEY, collapsed);
          this.sidebarCollapsed = JSON.parse(localStorage.getItem(SIDEBAR_COLLAPSED_KEY));
        }
      },
      logout: function() {
        localStorage.removeItem('token');
        window.location.href = '/login';
      },
      formatTimestamp: formatTimestamp
    }
  )
});

