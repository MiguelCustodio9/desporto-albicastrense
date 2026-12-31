import { env } from '$env/dynamic/public';
export const load = () => ({ apiBase: env.PUBLIC_API_BASE_URL?.replace(/\/$/, '') ?? '' });
