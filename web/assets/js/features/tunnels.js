/* features/tunnels.js - Tunnels feature (FSD: features layer) */
var tunnelsFeature = {
  data: function() {
    return {
      tunnels: [],
      showCreateTunnel: false,
      newTunnel: { name: '', ip: '', sshPort: 22, username: 'root', password: '', domain: '' },
      tunnelColumns: [
        { title: 'Имя', dataIndex: 'name', key: 'name', scopedSlots: { customRender: 'name' } },
        { title: 'IP', dataIndex: 'ip', key: 'ip', scopedSlots: { customRender: 'ip' } },
        { title: 'Домен', dataIndex: 'domain', key: 'domain', scopedSlots: { customRender: 'domain' } },
        { title: 'Статус', key: 'status', scopedSlots: { customRender: 'status' }, width: 130, align: 'center' },
        { title: 'Действия', key: 'action', scopedSlots: { customRender: 'action' }, width: 220, align: 'center' }
      ]
    };
  },
  methods: {
    loadTunnels: function() {
      var self = this;
      http.get('/tunnels').then(function(resp) {
        self.tunnels = (resp.data || []).map(function(t) {
          t._installing = false;
          return t;
        });
      }).catch(function() {});
    },
    createTunnel: function() {
      var self = this;
      self.creating = true;
      http.post('/tunnels', self.newTunnel).then(function() {
        self.$message.success('Сервер добавлен');
        self.showCreateTunnel = false;
        self.newTunnel = { name: '', ip: '', sshPort: 22, username: 'root', password: '', domain: '' };
        self.loadTunnels();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка добавления');
      }).finally(function() {
        self.creating = false;
      });
    },
    installTunnel: function(record) {
      var self = this;
      record._installing = true;
      self.$forceUpdate();
      http.post('/tunnels/' + record.id + '/install').then(function() {
        self.$message.success('Скрипт установлен');
        self.loadTunnels();
        self.loadStats();
      }).catch(function(err) {
        var msg = err.response && err.response.data && err.response.data.error ? err.response.data.error : 'Ошибка установки';
        self.$message.error(msg);
      }).finally(function() {
        record._installing = false;
        self.$forceUpdate();
      });
    },
    deleteTunnel: function(id) {
      var self = this;
      http.delete('/tunnels/' + id).then(function() {
        self.$message.success('Сервер удалён');
        self.loadTunnels();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка удаления');
      });
    },
    quickCreateTunnel: function() {
      this.showCreateTunnel = true;
      this.currentPage = 'tunnels';
    }
  }
};
