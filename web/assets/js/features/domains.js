/* features/domains.js - Domains feature (FSD: features layer) */
var domainsFeature = {
  data: function() {
    return {
      domains: [],
      newDomain: '',
      domainPage: 1,
      domainLimit: 15,
      domainTotal: 0,
      domainSearch: '',
      domainColumns: [
        { title: '#', dataIndex: 'id', key: 'id', width: 60, align: 'center' },
        { title: 'Домен', dataIndex: 'name', key: 'name', scopedSlots: { customRender: 'name' } },
        { title: '', key: 'action', scopedSlots: { customRender: 'action' }, width: 60, align: 'center' }
      ]
    };
  },
  methods: {
    loadDomains: function() {
      var self = this;
      self.loading = true;
      http.get('/domains', { params: { page: self.domainPage, limit: self.domainLimit } }).then(function(resp) {
        self.domains = resp.data.data || [];
        self.domainTotal = resp.data.total || 0;
      }).catch(function() {
        self.$message.error('Ошибка загрузки доменов');
      }).finally(function() {
        self.loading = false;
      });
    },
    onDomainPageChange: function(page) {
      this.domainPage = page;
      this.loadDomains();
    },
    addDomain: function() {
      var self = this;
      if (!self.newDomain) { self.$message.warning('Введите домен'); return; }
      http.post('/domains', { name: self.newDomain }).then(function() {
        self.$message.success('Домен добавлен');
        self.newDomain = '';
        self.loadDomains();
        self.loadStats();
      }).catch(function(err) {
        var msg = err.response && err.response.data && err.response.data.error ? err.response.data.error : 'Ошибка добавления';
        self.$message.error(msg);
      });
    },
    uploadDomains: function(file) {
      var self = this;
      var reader = new FileReader();
      reader.onload = function(e) {
        var lines = e.target.result.split('\n').map(function(l) { return l.trim(); }).filter(Boolean);
        http.post('/domains/upload', { domains: lines }).then(function(resp) {
          self.$message.success('Добавлено доменов: ' + resp.data.count);
          self.loadDomains();
          self.loadStats();
        }).catch(function() {
          self.$message.error('Ошибка загрузки');
        });
      };
      reader.readAsText(file);
      return false;
    },
    deleteDomain: function(id) {
      var self = this;
      http.delete('/domains/' + id).then(function() {
        self.$message.success('Домен удалён');
        self.loadDomains();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка удаления');
      });
    },
    deleteAllDomains: function() {
      var self = this;
      http.delete('/domains/all').then(function() {
        self.$message.success('Все домены удалены');
        self.loadDomains();
        self.loadStats();
      }).catch(function() {
        self.$message.error('Ошибка удаления');
      });
    }
  }
};
