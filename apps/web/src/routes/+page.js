import { env } from '$env/dynamic/public';

export const load = async ({ fetch }) => {
  const apiBase = env.PUBLIC_API_BASE_URL || 'http://localhost:8080';
  let apiStatus = 'indisponível';

  try {
    const response = await fetch(`${apiBase}/api/v1/health`);
    if (response.ok) apiStatus = 'operacional';
  } catch {
    // A homepage continua disponível mesmo quando a API ainda não está ligada.
  }

  return { apiStatus };
};