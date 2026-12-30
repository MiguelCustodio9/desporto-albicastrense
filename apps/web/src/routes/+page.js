import { env } from '$env/dynamic/public';

export const load = async ({ fetch }) => {
  const apiBase = env.PUBLIC_API_BASE_URL;
  let apiStatus = 'não configurada';

  if (apiBase) {
    apiStatus = 'indisponível';
    try {
      const response = await fetch(`${apiBase.replace(/\/$/, '')}/api/v1/health`);
      if (response.ok) apiStatus = 'operacional';
    } catch {
      // A homepage continua disponível mesmo quando a API ainda não está ligada.
    }
  }

  return { apiStatus };
};