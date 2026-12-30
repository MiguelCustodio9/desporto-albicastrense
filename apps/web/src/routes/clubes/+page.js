import { env } from '$env/dynamic/public';

const PAGE_SIZE = 20;

export const load = async ({ fetch, url }) => {
  const apiBase = env.PUBLIC_API_BASE_URL?.replace(/\/$/, '');
  const q = (url.searchParams.get('q') ?? '').trim().slice(0, 100);
  const municipality = (url.searchParams.get('municipality') ?? '').trim().slice(0, 100);
  const rawOffset = Number.parseInt(url.searchParams.get('offset') ?? '0', 10);
  const offset = Number.isFinite(rawOffset) && rawOffset > 0 ? rawOffset : 0;

  if (!apiBase) {
    return { clubs: [], municipalities: [], pagination: null, q, municipality, offset, apiAvailable: false };
  }

  /** @param {string} path */
  const getJSON = async (path) => {
    try {
      const response = await fetch(`${apiBase}${path}`);
      if (!response.ok) return null;
      return await response.json();
    } catch {
      return null;
    }
  };

  const params = new URLSearchParams({ limit: String(PAGE_SIZE), offset: String(offset) });
  if (q) params.set('q', q);
  if (municipality) params.set('municipality', municipality);

  const [clubsResult, municipalitiesResult] = await Promise.all([
    getJSON(`/api/v1/clubs?${params.toString()}`),
    getJSON('/api/v1/municipalities')
  ]);

  return {
    clubs: Array.isArray(clubsResult?.data) ? clubsResult.data : [],
    municipalities: Array.isArray(municipalitiesResult?.data) ? municipalitiesResult.data : [],
    pagination: clubsResult?.pagination ?? null,
    q,
    municipality,
    offset,
    apiAvailable: Boolean(clubsResult && municipalitiesResult)
  };
};
