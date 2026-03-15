const BASE_URL = "/api";

export async function apiFetch<T>(
  path: string,
  init?: RequestInit
): Promise<T> {
  const response = await fetch(`${BASE_URL}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...init,
  });
  if (!response.ok) {
    const message = (await response.text()).trim();
    throw new Error(message || `API error: ${response.status} ${response.statusText}`);
  }
  return response.json();
}
