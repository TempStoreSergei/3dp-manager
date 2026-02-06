export let mockSubscriptions = [
  {
    id: 'sub-123e4567-e89b-12d3-a456-426614174000',
    name: 'User One',
    uuid: '123e4567-e89b-12d3-a456-426614174000',
    inbounds: [
      {
        id: 1,
        xuiId: 10,
        port: 443,
        protocol: 'vless',
        remark: 'EU Server VLESS',
        link: 'vless://123e4567-e89b-12d3-a456-426614174000@eu.relay.example.com:443?security=tls&sni=google.com&type=tcp'
      },
      {
        id: 2,
        xuiId: 11,
        port: 8443,
        protocol: 'vmess',
        remark: 'EU Server VMESS',
        link: 'vmess://eyJhZGQiOiJldS5yZWxheS5leGFtcGxlLmNvbSIsImFpZCI6IjAiLCJob3N0IjoiZ29vZ2xlLmNvbSIsImlkIjoiMTIzZTQ1NjctZTg5Yi0xMmQzLWE0NTYtNDI2NjE0MTc0MDAwIiwibmV0Ijoid3MiLCJwYXRoIjoiLyIsInBvcnQiOiI4NDQzIiwicHMiOiJFVSBTZXJ2ZXIgVk1FU1MiLCJ0bHMiOiJ0bHMiLCJ0eXBlIjoibm9uZSIsInYiOiIyIn0='
      }
    ]
  },
  {
    id: 'sub-550e8400-e29b-41d4-a716-446655440001',
    name: 'User Two',
    uuid: '550e8400-e29b-41d4-a716-446655440001',
    inbounds: [
      {
        id: 3,
        xuiId: 12,
        port: 443,
        protocol: 'trojan',
        remark: 'Asia Server Trojan',
        link: 'trojan://550e8400-e29b-41d4-a716-446655440001@asia.relay.example.com:443?security=tls&sni=youtube.com&type=tcp'
      }
    ]
  },
  {
    id: 'sub-6ba7b810-9dad-11d1-80b4-00c04fd430c8',
    name: 'User Three',
    uuid: '6ba7b810-9dad-11d1-80b4-00c04fd430c8',
    inbounds: []
  }
];
