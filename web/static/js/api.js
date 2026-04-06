// web/static/js/api.js
// Frontend API İstemci

const API_BASE = 'http://localhost:8080/api/v1';

class TunAPI {
  // Tools
  static async getTools(page = 1, limit = 50, category = '', search = '') {
    const params = new URLSearchParams({ page, limit, category, search });
    const res = await fetch(`${API_BASE}/tools?${params}`);
    if (!res.ok) throw new Error('Failed to fetch tools');
    return res.json();
  }

  static async getTool(slug) {
    const res = await fetch(`${API_BASE}/tools/${slug}`);
    if (!res.ok) throw new Error('Tool not found');
    return res.json();
  }

  static async getCategories() {
    const res = await fetch(`${API_BASE}/tools/categories`);
    if (!res.ok) throw new Error('Failed to fetch categories');
    return res.json();
  }

  // Packages
  static async getPackages(page = 1, limit = 50) {
    const res = await fetch(`${API_BASE}/packages?page=${page}&limit=${limit}`);
    if (!res.ok) throw new Error('Failed to fetch packages');
    return res.json();
  }

  static async getPackage(name) {
    const res = await fetch(`${API_BASE}/packages/${name}`);
    if (!res.ok) throw new Error('Package not found');
    return res.json();
  }

  static async submitPackage(package, token) {
    const res = await fetch(`${API_BASE}/packages`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
      },
      body: JSON.stringify(package),
    });
    if (!res.ok) throw new Error('Failed to submit package');
    return res.json();
  }

  static async votePackage(name, token) {
    const res = await fetch(`${API_BASE}/packages/${name}/vote`, {
      method: 'PUT',
      headers: {
        'Authorization': `Bearer ${token}`,
      },
    });
    if (!res.ok) throw new Error('Failed to vote');
    return res.json();
  }

  // Releases
  static async getLatestRelease() {
    const res = await fetch(`${API_BASE}/releases/latest`);
    if (!res.ok) throw new Error('Failed to fetch latest release');
    return res.json();
  }

  static async getReleases(page = 1, limit = 20) {
    const res = await fetch(`${API_BASE}/releases?page=${page}&limit=${limit}`);
    if (!res.ok) throw new Error('Failed to fetch releases');
    return res.json();
  }

  static async getMirrors() {
    const res = await fetch(`${API_BASE}/mirrors`);
    if (!res.ok) throw new Error('Failed to fetch mirrors');
    return res.json();
  }

  // Health check
  static async health() {
    const res = await fetch(`${API_BASE.replace('/api/v1', '')}/health`);
    if (!res.ok) throw new Error('API is down');
    return res.json();
  }
}

export default TunAPI;
