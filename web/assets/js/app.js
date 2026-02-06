Vue.use(antd);

var http = axios.create({ baseURL: '/api' });

http.interceptors.request.use(function(config) {
    var token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = 'Bearer ' + token;
    }
    return config;
});

http.interceptors.response.use(
    function(response) { return response; },
    function(error) {
        if (error.response && error.response.status === 401) {
            localStorage.removeItem('token');
            window.location.href = '/login';
        }
        return Promise.reject(error);
    }
);

new Vue({
    el: '#app',
    delimiters: ['[[', ']]'],
    data: function() {
        return {
            collapsed: false,
            currentPage: 'subscriptions',
            loading: false,
            creating: false,
            saving: false,
            checking: false,
            rotating: false,
            updatingProfile: false,
            showHelp: false,

            // Subscriptions
            subscriptions: [],
            showCreateSub: false,
            newSubName: '',
            selectedServer: 'main',
            showConfigsModal: false,
            currentConfigs: [],
            subColumns: [
                { title: 'Имя', dataIndex: 'name', key: 'name' },
                { title: 'UUID', dataIndex: 'uuid', key: 'uuid', ellipsis: true },
                { title: 'Инбаунды', key: 'inbounds', scopedSlots: { customRender: 'inbounds' } },
                { title: 'Действия', key: 'action', scopedSlots: { customRender: 'action' }, width: 200 }
            ],

            // Domains
            domains: [],
            newDomain: '',
            domainPage: 1,
            domainLimit: 10,
            domainTotal: 0,
            domainColumns: [
                { title: 'ID', dataIndex: 'id', key: 'id', width: 80 },
                { title: 'Домен', dataIndex: 'name', key: 'name' },
                { title: 'Действия', key: 'action', scopedSlots: { customRender: 'action' }, width: 100 }
            ],

            // Tunnels
            tunnels: [],
            showCreateTunnel: false,
            newTunnel: { name: '', ip: '', sshPort: 22, username: 'root', password: '', domain: '' },
            tunnelColumns: [
                { title: 'Имя', dataIndex: 'name', key: 'name' },
                { title: 'IP', dataIndex: 'ip', key: 'ip' },
                { title: 'Домен', dataIndex: 'domain', key: 'domain' },
                { title: 'Статус', key: 'status', scopedSlots: { customRender: 'status' } },
                { title: 'Действия', key: 'action', scopedSlots: { customRender: 'action' }, width: 250 }
            ],

            // Settings
            settings: {},
            rotationInterval: 1440,
            adminLogin: 'admin',
            adminPassword: ''
        };
    },
    created: function() {
        if (!localStorage.getItem('token')) {
            window.location.href = '/login';
            return;
        }
        this.loadSubscriptions();
        this.loadTunnels();
        this.loadSettings();
    },
    methods: {
        navigateTo: function(e) {
            this.currentPage = e.key;
            if (e.key === 'subscriptions') this.loadSubscriptions();
            else if (e.key === 'domains') this.loadDomains();
            else if (e.key === 'tunnels') this.loadTunnels();
            else if (e.key === 'settings') this.loadSettings();
        },

        logout: function() {
            localStorage.removeItem('token');
            window.location.href = '/login';
        },

        // --- Subscriptions ---
        loadSubscriptions: function() {
            var self = this;
            self.loading = true;
            http.get('/subscriptions').then(function(resp) {
                self.subscriptions = resp.data || [];
            }).catch(function(err) {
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
            }).catch(function() {
                self.$message.error('Ошибка удаления');
            });
        },

        copySubLink: function(record) {
            var link = window.location.origin + '/bus/' + record.uuid;
            if (this.selectedServer !== 'main') {
                var tunnelId = this.selectedServer.replace('tunnel_', '');
                link += '/' + tunnelId;
            }
            navigator.clipboard.writeText(link).then(function() {
                antd.message.success('Ссылка скопирована');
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
            this.currentConfigs = (record.inbounds || []).map(function(ib) { return ib.link; }).filter(Boolean);
            this.showConfigsModal = true;
        },

        // --- Domains ---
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
            }).catch(function() {
                self.$message.error('Ошибка добавления');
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
            }).catch(function() {
                self.$message.error('Ошибка удаления');
            });
        },

        deleteAllDomains: function() {
            var self = this;
            http.delete('/domains/all').then(function() {
                self.$message.success('Все домены удалены');
                self.loadDomains();
            }).catch(function() {
                self.$message.error('Ошибка удаления');
            });
        },

        // --- Tunnels ---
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
            http.post('/tunnels/' + record.id + '/install').then(function(resp) {
                self.$message.success('Скрипт установлен');
                self.loadTunnels();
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
            }).catch(function() {
                self.$message.error('Ошибка удаления');
            });
        },

        // --- Settings ---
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
                    self.$message.success('Подключение успешно');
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
        },

        formatTimestamp: function(ts) {
            if (!ts || ts === '0') return '-';
            var d = new Date(parseInt(ts));
            return d.toLocaleString('ru-RU');
        }
    }
});
