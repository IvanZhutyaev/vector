export type ApiPayload = Record<string, unknown>
export type AuthTokens = { access_token: string; refresh_token: string }
export type AuthResponse = {
  user: { id: string; email: string; role: string }
  tokens: AuthTokens
}
export type ApiPaged<T> = { items: T[]; total: number; limit: number; offset: number }
