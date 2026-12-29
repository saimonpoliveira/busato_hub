export function getApiErrorMessage(error: unknown, fallback: string): string {
  const message = (error as { response?: { data?: { message?: string } } })?.response?.data?.message;
  const trimmed = message?.trim();
  return trimmed || fallback;
}
