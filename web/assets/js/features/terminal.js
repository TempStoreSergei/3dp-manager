/* features/terminal.js - SSH Terminal feature (FSD: features layer) */
var terminalFeature = {
  data: function() {
    return {
      terminalTunnelId: null,
      terminalConnected: false,
      terminalWs: null,
      terminalInstance: null,
      terminalFitAddon: null
    };
  },
  methods: {
    connectTerminal: function() {
      var self = this;
      if (!self.terminalTunnelId) {
        self.$message.warning('Выберите сервер');
        return;
      }
      self.disconnectTerminal();

      var token = localStorage.getItem('token');
      var proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      var url = proto + '//' + window.location.host + '/ws/terminal?tunnelId=' + self.terminalTunnelId + '&token=' + encodeURIComponent(token);

      if (typeof Terminal === 'undefined') {
        self.$message.error('xterm.js не загружен. Проверьте подключение к интернету.');
        return;
      }

      var term = new Terminal({
        cursorBlink: true,
        fontSize: 14,
        fontFamily: "'JetBrains Mono', 'Fira Code', 'Cascadia Code', monospace",
        theme: {
          background: '#0f172a',
          foreground: '#e2e8f0',
          cursor: '#10b981',
          cursorAccent: '#0f172a',
          selectionBackground: 'rgba(16, 185, 129, 0.3)',
          black: '#1e293b',
          red: '#f43f5e',
          green: '#10b981',
          yellow: '#f59e0b',
          blue: '#3b82f6',
          magenta: '#8b5cf6',
          cyan: '#06b6d4',
          white: '#f1f5f9'
        },
        scrollback: 5000
      });

      var fitAddon = null;
      if (typeof FitAddon !== 'undefined') {
        fitAddon = new FitAddon.FitAddon();
        term.loadAddon(fitAddon);
      }

      var container = document.getElementById('terminal-container');
      if (!container) return;
      container.innerHTML = '';
      term.open(container);

      if (fitAddon) {
        fitAddon.fit();
      }

      term.write('\r\n\x1b[32mConnecting to server...\x1b[0m\r\n');

      var ws = new WebSocket(url);
      ws.onopen = function() {
        self.terminalConnected = true;
        self.$forceUpdate();
      };
      ws.onmessage = function(event) {
        term.write(event.data);
      };
      ws.onclose = function() {
        self.terminalConnected = false;
        term.write('\r\n\x1b[31mConnection closed.\x1b[0m\r\n');
        self.$forceUpdate();
      };
      ws.onerror = function() {
        self.terminalConnected = false;
        term.write('\r\n\x1b[31mConnection error.\x1b[0m\r\n');
        self.$forceUpdate();
      };

      term.onData(function(data) {
        if (ws.readyState === WebSocket.OPEN) {
          ws.send(data);
        }
      });

      self.terminalWs = ws;
      self.terminalInstance = term;
      self.terminalFitAddon = fitAddon;

      if (!self._terminalResizeListener) {
        self._terminalResizeListener = function() {
          if (self.terminalFitAddon) self.terminalFitAddon.fit();
        };
        window.addEventListener('resize', self._terminalResizeListener);
      }
    },
    disconnectTerminal: function() {
      if (this.terminalWs) {
        this.terminalWs.close();
        this.terminalWs = null;
      }
      if (this.terminalInstance) {
        this.terminalInstance.dispose();
        this.terminalInstance = null;
      }
      this.terminalConnected = false;
      this.terminalFitAddon = null;
    }
  }
};
