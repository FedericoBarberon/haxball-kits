import { AppError, type AppErrorCode } from '../../application/errors'
import type { CommunityService, Page } from '../../application/ports'
import { normalizeHexColor, type HexColor } from '../../domain/color'
import type { Shirt } from '../../domain/shirt'

interface ApiShirt {
  id: string
  name: string
  angle: number
  textColor: string
  colors: string[]
  createdAt: number
}

interface ShirtListResponse {
  items: ApiShirt[]
  total: number
}

interface CreateShirtRequest {
  id: string
  name: string
  angle: number
  textColor: string
  colors: string[]
}

function toDomainColor(value: string): HexColor {
  const normalized = normalizeHexColor(value)
  if (!normalized) {
    throw new AppError('NETWORK', 'Community service returned an invalid color.')
  }
  return normalized
}

function toShirt(apiShirt: ApiShirt): Shirt {
  return {
    id: apiShirt.id,
    name: apiShirt.name,
    angle: apiShirt.angle,
    textColor: toDomainColor(apiShirt.textColor),
    colors: apiShirt.colors.map(toDomainColor),
    createdAt: apiShirt.createdAt,
  }
}

function errorCodeFromStatus(status: number): AppErrorCode {
  switch (status) {
    case 400:
    case 413:
    case 415:
      return 'INVALID_INPUT'
    case 401:
      return 'UNAUTHORIZED'
    case 403:
      return 'FORBIDDEN'
    case 404:
      return 'NOT_FOUND'
    case 409:
      return 'CONFLICT'
    case 429:
      return 'RATE_LIMITED'
    case 507:
      return 'CAPACITY'
    default:
      return 'NETWORK'
  }
}

export class HttpCommunityService implements CommunityService {
  private readonly baseUrl: string
  private readonly fetcher: typeof fetch

  constructor(
    baseUrl: string,
    fetcher: typeof fetch = fetch,
  ) {
    this.baseUrl = baseUrl
    this.fetcher = fetcher.bind(globalThis)
  }

  async list(params: { page: number; pageSize: number }): Promise<Page<Shirt>> {
    const query = new URLSearchParams({ page: String(params.page), pageSize: String(params.pageSize) })
    const result = await this.request<ShirtListResponse>(`/shirts?${query.toString()}`)
    return { items: result.items.map(toShirt), total: result.total }
  }

  async publish(shirt: Shirt): Promise<{ ownerToken: string }> {
    const payload: CreateShirtRequest = {
      id: shirt.id,
      name: shirt.name,
      angle: shirt.angle,
      textColor: shirt.textColor,
      colors: [...shirt.colors],
    }
    return this.request<{ ownerToken: string }>('/shirts', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
  }

  async remove(id: string, ownerToken: string): Promise<void> {
    await this.request<void>(`/shirts/${encodeURIComponent(id)}`, {
      method: 'DELETE',
      headers: { 'X-Owner-Token': ownerToken },
    })
  }

  private async request<T>(path: string, init?: RequestInit): Promise<T> {
    let response: Response
    try {
      response = await this.fetcher(`${this.baseUrl.replace(/\/$/, '')}${path}`, init)
    } catch (error) {
      throw new AppError('NETWORK', 'Community service is unavailable.', { cause: error })
    }

    if (!response.ok) {
      const body = await response.json().catch(() => null) as { error?: string } | null
      throw new AppError(
        errorCodeFromStatus(response.status),
        body?.error ?? `Community request failed (${response.status}).`,
      )
    }
    if (response.status === 204) return undefined as T
    try {
      return await response.json() as T
    } catch (error) {
      throw new AppError('NETWORK', 'Community service returned an invalid response.', { cause: error })
    }
  }
}
