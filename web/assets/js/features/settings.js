/* features/settings.js - Settings feature (FSD: features layer) */
var settingsFeature = {
  data: function() {
    return {
      settings: {},
      rotationInterval: 1440,
      adminLogin: 'admin',
      adminPassword: '',
      saving: false,
      checking: false,
      rotating: false,
      updatingProfile: false
    };
  },
  methods: {
    loadSettings: function() {
      var self = this;
      http.get('/settings').then(function(resp) {
        self.settings = resp.data || {};
        self.rotationInterval = parseInt(self.settings.rotation_interval) || 1440;
        self.adminLogin = self.settings.admin_login || 'admin';
      }).catch(function() {});
    },
    saveSettings: function() {
      var self = this;
      self.saving = true;
      http.post('/settings', {
        xui_url: self.settings.xui_url || '',
        xui_login: self.settings.xui_login || '',
        xui_password: self.settings.xui_password || ''
      }).then(function() {
        self.$message.success('Настройки сохранены');
        self.loadSettings();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка сохранения');
      }).finally(function() {
        self.saving = false;
      });
    },
    saveRotationSettings: function() {
      var self = this;
      self.saving = true;
      http.post('/settings', {
        rotation_interval: String(self.rotationInterval)
      }).then(function() {
        self.$message.success('Интервал сохранён');
        self.loadSettings();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка сохранения');
      }).finally(function() {
        self.saving = false;
      });
    },
    checkConnection: function() {
      var self = this;
      self.checking = true;
      http.post('/settings/check', {
        xui_url: self.settings.xui_url,
        xui_login: self.settings.xui_login,
        xui_password: self.settings.xui_password
      }).then(function(resp) {
        if (resp.data.success) {
          self.$message.success('Подключение успешно!');
        } else {
          self.$message.error('Не удалось подключиться');
        }
      }).catch(function() {
        self.$message.error('Ошибка проверки');
      }).finally(function() {
        self.checking = false;
      });
    },
    toggleRotation: function() {
      var self = this;
      var newStatus = self.settings.rotation_status === 'active' ? 'stopped' : 'active';
      http.post('/settings', { rotation_status: newStatus }).then(function() {
        self.$message.success(newStatus === 'active' ? 'Ротация запущена' : 'Ротация остановлена');
        self.loadSettings();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка');
      });
    },
    forceRotation: function() {
      var self = this;
      self.rotating = true;
      http.post('/rotation/rotate-all').then(function(resp) {
        if (resp.data.success) {
          self.$message.success('Ротация выполнена');
        } else {
          self.$message.error(resp.data.message || 'Ошибка ротации');
        }
        self.loadSettings();
        self.loadStats();
        self.loadSubscriptions();
      }).catch(function(err) {
        var msg = err.response && err.response.data && err.response.data.message ? err.response.data.message : 'Ошибка ротации';
        self.$message.error(msg);
      }).finally(function() {
        self.rotating = false;
      });
    },
    updateProfile: function() {
      var self = this;
      self.updatingProfile = true;
      var data = { login: self.adminLogin };
      if (self.adminPassword) {
        data.password = self.adminPassword;
      }
      http.post('/auth/update-profile', data).then(function() {
        self.$message.success('Профиль обновлён');
        self.adminPassword = '';
      }).catch(function() {
        self.$message.error('Ошибка обновления');
      }).finally(function() {
        self.updatingProfile = false;
      });
    }
  }
};
