/* features/dashboard.js - Dashboard feature (FSD: features layer) */
var dashboardFeature = {
  data: function() {
    return {
      stats: {
        subscriptions: 0,
        domains: 0,
        tunnels: 0,
        activeTunnels: 0,
        inbounds: 0,
        rotationStatus: 'stopped',
        rotationInterval: '1440',
        lastRotation: '0',
        xuiHost: '',
        xuiIP: '',
        xuiGeoCountry: '',
        xuiGeoFlag: '',
        xuiConfigured: false
      }
    };
  },
  methods: {
    loadStats: function() {
      var self = this;
      http.get('/stats').then(function(resp) {
        self.stats = resp.data || self.stats;
      }).catch(function() {});
    },
    getRotationStatusText: function() {
      return this.stats.rotationStatus === 'active' ? 'Активна' : 'Остановлена';
    },
    getRotationStatusColor: function() {
      return this.stats.rotationStatus === 'active' ? 'green' : 'orange';
    },
    getLastRotationText: function() {
      return formatRelativeTime(this.stats.lastRotation);
    },
    getIntervalText: function() {
      return formatInterval(this.stats.rotationInterval);
    }
  }
};
