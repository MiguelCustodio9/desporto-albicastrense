import { env } from '$env/dynamic/public';

const emptyData = { municipalities: [], modalities: [], apiStatus: 'não configurada' };

export const load = async ({ fetch }) => {
  const apiBase = env.PUBLIC_API_BASE_URL?.replace(/\/$/, '');
  if (!apiBase) return emptyData;

  /** @param {string} path */
  const requestJSON = async (path) => {
    try {
      const response = await fetch(`${apiBase}${path}`);
      if (!response.ok) return null;
      return await response.json();
    } catch {
      return null;
    }
  };

  const [health, municipalitiesResult, modalitiesResult] = await Promise.all([
    requestJSON('/api/v1/health'),
    requestJSON('/api/v1/municipalities'),
    requestJSON('/api/v1/modalities')
  ]);

  return {
    apiStatus: health?.status === 'ok' ? 'operacional' : 'indisponível',
    municipalities: Array.isArray(municipalitiesResult?.data) ? municipalitiesResult.data : [],
    modalities: Array.isArray(modalitiesResult?.data) ? modalitiesResult.data : []
  };
};
