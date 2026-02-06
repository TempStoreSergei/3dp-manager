export let mockTunnels = [
  {
    id: 1,
    name: 'EU Server',
    ip: '185.12.34.56',
    sshPort: 22,
    username: 'root',
    isInstalled: true,
    domain: 'eu.relay.example.com'
  },
  {
    id: 2,
    name: 'US Server',
    ip: '192.168.1.100',
    sshPort: 22,
    username: 'root',
    isInstalled: false,
    domain: ''
  },
  {
    id: 3,
    name: 'Asia Relay',
    ip: '203.0.113.42',
    sshPort: 2222,
    username: 'admin',
    isInstalled: true,
    domain: 'asia.relay.example.com'
  }
];
