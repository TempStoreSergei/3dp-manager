/* features/subscriptions.js - Subscriptions feature (FSD: features layer) */
var subscriptionsFeature = {
  data: function() {
    return {
      subscriptions: [],
      showCreateSub: false,
      newSubName: '',
      selectedServer: 'main',
      showConfigsModal: false,
      currentConfigs: [],
      currentConfigsSub: null,
      subColumns: [
        { title: 'Имя', dataIndex: 'name', key: 'name', scopedSlots: { customRender: 'name' } },
        { title: 'UUID', dataIndex: 'uuid', key: 'uuid', scopedSlots: { customRender: 'uuid' }, ellipsis: true },
        { title: 'Инбаунды', key: 'inbounds', scopedSlots: { customRender: 'inbounds' }, width: 100, align: 'center' },
        { title: 'Действия', key: 'action', scopedSlots: { customRender: 'action' }, width: 200, align: 'center' }
      ]
    };
  },
  methods: {
    loadSubscriptions: function() {
      var self = this;
      self.loading = true;
      http.get('/subscriptions').then(function(resp) {
        self.subscriptions = resp.data || [];
      }).catch(function() {
        self.$message.error('Ошибка загрузки подписок');
      }).finally(function() {
        self.loading = false;
      });
    },
    createSubscription: function() {
      var self = this;
      if (!self.newSubName) { self.$message.warning('Введите имя'); return; }
      self.creating = true;
      http.post('/subscriptions', { name: self.newSubName }).then(function() {
        self.$message.success('Подписка создана');
        self.showCreateSub = false;
        self.newSubName = '';
        self.loadSubscriptions();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка создания');
      }).finally(function() {
        self.creating = false;
      });
    },
    deleteSub: function(id) {
      var self = this;
      http.delete('/subscriptions/' + id).then(function() {
        self.$message.success('Подписка удалена');
        self.loadSubscriptions();
        self.loadStats();
      }).catch(function(err) {
        var msg = err.response && err.response.data && err.response.data.error ? err.response.data.error : 'Ошибка удаления';
        self.$message.error(msg);
      });
    },
    copySubLink: function(record) {
      var link = window.location.origin + '/bus/' + record.uuid;
      if (this.selectedServer !== 'main') {
        var tunnelId = this.selectedServer.replace('tunnel_', '');
        link += '/' + tunnelId;
      }
      var self = this;
      copyToClipboard(link).then(function(ok) {
        if (ok) self.$message.success('Ссылка скопирована');
        else self.$message.error('Ошибка копирования');
      });
    },
    openSubLink: function(record) {
      var link = '/bus/' + record.uuid;
      if (this.selectedServer !== 'main') {
        var tunnelId = this.selectedServer.replace('tunnel_', '');
        link += '/' + tunnelId;
      }
      window.open(link, '_blank');
    },
    showConfigs: function(record) {
      this.currentConfigsSub = record.name;
      this.currentConfigs = (record.inbounds || []).map(function(ib) { return ib.link; }).filter(Boolean);
      this.showConfigsModal = true;
    },
    getSubLink: function(record) {
      var link = window.location.origin + '/bus/' + record.uuid;
      if (this.selectedServer !== 'main') {
        link += '/' + this.selectedServer.replace('tunnel_', '');
      }
      return link;
    },
    copyConfigLink: function(link) {
      var self = this;
      copyToClipboard(link).then(function(ok) {
        if (ok) self.$message.success('Скопировано');
      });
    },
    quickCreateSubscription: function() {
      this.showCreateSub = true;
      this.currentPage = 'subscriptions';
    }
  }
};
