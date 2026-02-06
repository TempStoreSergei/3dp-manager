import { http, HttpResponse, delay } from 'msw';
import { mockUser } from './data/auth';
import { mockDomains } from './data/domains';
import { mockTunnels } from './data/tunnels';
import { mockSubscriptions } from './data/subscriptions';
import { mockSettings } from './data/settings';

const BASE_URL = '/api';

export const handlers = [
  // ==================== AUTH ====================

  // POST /api/auth/login
  http.post(`${BASE_URL}/auth/login`, async ({ request }) => {
    await delay(300);
    const body: any = await request.json();

    if (body.login === mockUser.login && body.password === mockUser.password) {
      return HttpResponse.json({ access_token: mockUser.access_token });
    }

    return HttpResponse.json(
      { message: 'Invalid credentials' },
      { status: 401 }
    );
  }),

  // POST /api/auth/update-profile
  http.post(`${BASE_URL}/auth/update-profile`, async ({ request }) => {
    await delay(200);
    const body: any = await request.json();

    if (body.login) {
      mockUser.login = body.login;
    }
    if (body.password) {
      mockUser.password = body.password;
    }

    return HttpResponse.json({ success: true });
  }),

  // ==================== DOMAINS ====================

  // GET /api/domains?page=N&limit=M
  http.get(`${BASE_URL}/domains`, async ({ request }) => {
    await delay(300);
    const url = new URL(request.url);
    const page = parseInt(url.searchParams.get('page') || '1');
    const limit = parseInt(url.searchParams.get('limit') || '10');

    const start = (page - 1) * limit;
    const end = start + limit;
    const paginatedData = mockDomains.slice(start, end);

    return HttpResponse.json({
      data: paginatedData,
      total: mockDomains.length
    });
  }),

  // POST /api/domains
  http.post(`${BASE_URL}/domains`, async ({ request }) => {
    await delay(200);
    const body: any = await request.json();

    const newDomain = {
      id: Math.max(...mockDomains.map(d => d.id), 0) + 1,
      name: body.name
    };

    mockDomains.push(newDomain);
    return HttpResponse.json(newDomain, { status: 201 });
  }),

  // POST /api/domains/upload
  http.post(`${BASE_URL}/domains/upload`, async ({ request }) => {
    await delay(500);
    const body: any = await request.json();

    const validDomains = body.domains.filter((d: string) => d && d.trim());
    let count = 0;

    validDomains.forEach((name: string) => {
      if (!mockDomains.find(d => d.name === name.trim())) {
        mockDomains.push({
          id: Math.max(...mockDomains.map(d => d.id), 0) + 1,
          name: name.trim()
        });
        count++;
      }
    });

    return HttpResponse.json({ count });
  }),

  // DELETE /api/domains/:id
  http.delete(`${BASE_URL}/domains/:id`, async ({ params }) => {
    await delay(200);
    const index = mockDomains.findIndex(d => d.id === Number(params.id));

    if (index !== -1) {
      mockDomains.splice(index, 1);
      return new HttpResponse(null, { status: 204 });
    }

    return HttpResponse.json(
      { message: 'Domain not found' },
      { status: 404 }
    );
  }),

  // DELETE /api/domains/all
  http.delete(`${BASE_URL}/domains/all`, async () => {
    await delay(300);
    mockDomains.length = 0;
    return new HttpResponse(null, { status: 204 });
  }),

  // ==================== TUNNELS ====================

  // GET /api/tunnels
  http.get(`${BASE_URL}/tunnels`, async () => {
    await delay(250);
    return HttpResponse.json(mockTunnels);
  }),

  // POST /api/tunnels
  http.post(`${BASE_URL}/tunnels`, async ({ request }) => {
    await delay(300);
    const body: any = await request.json();

    const newTunnel = {
      ...body,
      id: Math.max(...mockTunnels.map(t => t.id), 0) + 1,
      isInstalled: false
    };

    mockTunnels.push(newTunnel);
    return HttpResponse.json(newTunnel, { status: 201 });
  }),

  // POST /api/tunnels/:id/install
  http.post(`${BASE_URL}/tunnels/:id/install`, async ({ params }) => {
    await delay(2000); // Имитация долгой установки

    const tunnel = mockTunnels.find(t => t.id === Number(params.id));

    if (tunnel) {
      tunnel.isInstalled = true;
      return HttpResponse.json({
        success: true,
        message: 'Скрипт успешно установлен на сервер'
      });
    }

    return HttpResponse.json(
      { success: false, message: 'Tunnel not found' },
      { status: 404 }
    );
  }),

  // DELETE /api/tunnels/:id
  http.delete(`${BASE_URL}/tunnels/:id`, async ({ params }) => {
    await delay(200);
    const index = mockTunnels.findIndex(t => t.id === Number(params.id));

    if (index !== -1) {
      mockTunnels.splice(index, 1);
      return new HttpResponse(null, { status: 204 });
    }

    return HttpResponse.json(
      { message: 'Tunnel not found' },
      { status: 404 }
    );
  }),

  // ==================== SUBSCRIPTIONS ====================

  // GET /api/subscriptions
  http.get(`${BASE_URL}/subscriptions`, async () => {
    await delay(300);
    return HttpResponse.json(mockSubscriptions);
  }),

  // POST /api/subscriptions
  http.post(`${BASE_URL}/subscriptions`, async ({ request }) => {
    await delay(400);
    const body: any = await request.json();

    const uuid = crypto.randomUUID();
    const newSub = {
      id: `sub-${uuid}`,
      name: body.name,
      uuid: uuid,
      inbounds: []
    };

    mockSubscriptions.push(newSub);
    return HttpResponse.json(newSub, { status: 201 });
  }),

  // DELETE /api/subscriptions/:id
  http.delete(`${BASE_URL}/subscriptions/:id`, async ({ params }) => {
    await delay(200);
    const index = mockSubscriptions.findIndex(s => s.id === params.id);

    if (index !== -1) {
      mockSubscriptions.splice(index, 1);
      return new HttpResponse(null, { status: 204 });
    }

    return HttpResponse.json(
      { message: 'Subscription not found' },
      { status: 404 }
    );
  }),

  // ==================== SETTINGS ====================

  // GET /api/settings
  http.get(`${BASE_URL}/settings`, async () => {
    await delay(200);
    return HttpResponse.json(mockSettings);
  }),

  // POST /api/settings
  http.post(`${BASE_URL}/settings`, async ({ request }) => {
    await delay(300);
    const body: any = await request.json();

    Object.assign(mockSettings, body);
    return HttpResponse.json({ success: true });
  }),

  // POST /api/settings/check
  http.post(`${BASE_URL}/settings/check`, async () => {
    await delay(1000);
    // В demo режиме всегда успех
    return HttpResponse.json({ success: true });
  }),

  // ==================== ROTATION ====================

  // POST /api/rotation/rotate-all
  http.post(`${BASE_URL}/rotation/rotate-all`, async () => {
    await delay(1500);

    // Обновляем timestamp последней ротации
    mockSettings.last_rotation_timestamp = Date.now().toString();

    // Генерируем новые inbounds для всех подписок
    mockSubscriptions.forEach(sub => {
      if (sub.inbounds.length > 0) {
        sub.inbounds = sub.inbounds.map((inbound, index) => ({
          ...inbound,
          id: Date.now() + index,
          link: inbound.link.replace(/\d{13}/g, Date.now().toString())
        }));
      }
    });

    return HttpResponse.json({
      success: true,
      message: 'Ротация успешно выполнена! Обновлено подписок: ' + mockSubscriptions.filter(s => s.inbounds.length > 0).length
    });
  }),
];
