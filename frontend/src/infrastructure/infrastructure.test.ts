import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AsyncStorage } from './storage/storage'
import { LocalStorageFavoritesRepository, LocalStorageShirtRepository } from './storage/localStorageRepositories'
import { MockCommunityService } from './community/mockCommunityService'
import { HttpCommunityService } from './community/httpCommunityService'
import { ChromeGameBridge, hasExtensionScripting, type ChromeApi } from './game/chromeGameBridge'
import type { OwnShirt } from '../domain/shirt'

function memoryStorage(): AsyncStorage & { values: Map<string, string> } {
  const values = new Map<string, string>()
  return {
    values,
    getItem: async (key) => values.get(key) ?? null,
    setItem: async (key, value) => {
      values.set(key, value)
    },
  }
}

const shirt: OwnShirt = {
  id: 'shirt-1',
  name: 'Local',
  angle: 12,
  textColor: '#FFFFFF',
  colors: ['#D64545'],
  createdAt: 20,
  published: false,
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('infrastructure adapters', () => {
  it('returns an empty list for missing or corrupt local data', async () => {
    const storage = memoryStorage()
    storage.values.set('hk:shirts:v1', '{bad json')
    const repository = new LocalStorageShirtRepository(storage)

    expect(await repository.list()).toEqual([])
  })

  it('sorts and deduplicates local shirts and favorites', async () => {
    const storage = memoryStorage()
    const shirts = new LocalStorageShirtRepository(storage)
    await shirts.add({ ...shirt, createdAt: 1 })
    await shirts.add({ ...shirt, createdAt: 3, name: 'Newest' })
    expect((await shirts.list()).map((item) => item.name)).toEqual(['Newest'])

    const favorites = new LocalStorageFavoritesRepository(storage)
    await favorites.add({ shirt, source: 'own', addedAt: 1 })
    await favorites.add({ shirt: { ...shirt, name: 'Updated' }, source: 'own', addedAt: 2 })
    expect((await favorites.list())[0].shirt.name).toBe('Updated')
  })

  it('publishes and enforces the mock owner token with HTTP-like errors', async () => {
    const storage = memoryStorage()
    const service = new MockCommunityService(storage, 0, [])
    const localShirt: OwnShirt = { ...shirt, published: false, ownerToken: 'local-secret' }
    const { ownerToken } = await service.publish(localShirt)

    const listed = await service.list({ page: 1, pageSize: 12 })
    expect(listed.items[0]).not.toHaveProperty('published')
    expect(listed.items[0]).not.toHaveProperty('ownerToken')
    await expect(service.publish(shirt)).rejects.toMatchObject({ code: 'CONFLICT' })
    await expect(service.remove(shirt.id, '')).rejects.toMatchObject({ code: 'UNAUTHORIZED' })
    await expect(service.remove(shirt.id, 'wrong-token')).rejects.toMatchObject({ code: 'FORBIDDEN' })
    await service.remove(shirt.id, ownerToken)
    expect((await service.list({ page: 1, pageSize: 12 })).total).toBe(0)
  })

  it('maps HTTP community list requests and normalizes public shirt data', async () => {
    const fetcher = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      expect(String(input)).toBe('https://api.example/shirts?page=1&pageSize=12')
      expect(init).toBeUndefined()
      return new Response(JSON.stringify({
        items: [{
          id: shirt.id,
          name: shirt.name,
          angle: shirt.angle,
          textColor: '#aabbcc',
          colors: ['#ff0000'],
          createdAt: 123,
          ownerToken: 'secret-token',
          ownerTokenHash: 'secret-hash',
        }],
        total: 1,
      }), { status: 200 })
    })
    const service = new HttpCommunityService('https://api.example/', fetcher)

    expect(await service.list({ page: 1, pageSize: 12 })).toEqual({
      items: [{
        id: shirt.id,
        name: shirt.name,
        angle: shirt.angle,
        textColor: '#AABBCC',
        colors: ['#FF0000'],
        createdAt: 123,
      }],
      total: 1,
    })
  })

  it('publishes only the public creation DTO', async () => {
    const fetcher = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => new Response(
      JSON.stringify({ ownerToken: 'token-1' }),
      { status: 201 },
    ))
    const service = new HttpCommunityService('https://api.example', fetcher)
    const ownShirt: OwnShirt = { ...shirt, published: false, ownerToken: 'do-not-send' }

    expect(await service.publish(ownShirt)).toEqual({ ownerToken: 'token-1' })
    const [input, init] = fetcher.mock.calls[0]
    expect(String(input)).toBe('https://api.example/shirts')
    expect(init).toEqual({
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id: ownShirt.id,
        name: ownShirt.name,
        angle: ownShirt.angle,
        textColor: ownShirt.textColor,
        colors: ownShirt.colors,
      }),
    })
    const body = JSON.parse(String(init?.body)) as Record<string, unknown>
    expect(body).not.toHaveProperty('createdAt')
    expect(body).not.toHaveProperty('published')
    expect(body).not.toHaveProperty('ownerToken')
  })

  it('deletes with an encoded id and owner token header', async () => {
    const fetcher = vi.fn(async (_input: RequestInfo | URL, _init?: RequestInit) => new Response(null, { status: 204 }))
    const service = new HttpCommunityService('https://api.example', fetcher)

    await service.remove('id/with space', 'token-1')

    const [input, init] = fetcher.mock.calls[0]
    expect(String(input)).toBe('https://api.example/shirts/id%2Fwith%20space')
    expect(init).toEqual({
      method: 'DELETE',
      headers: { 'X-Owner-Token': 'token-1' },
    })
  })

  it.each([
    [400, 'INVALID_INPUT'],
    [401, 'UNAUTHORIZED'],
    [403, 'FORBIDDEN'],
    [404, 'NOT_FOUND'],
    [409, 'CONFLICT'],
    [413, 'INVALID_INPUT'],
    [415, 'INVALID_INPUT'],
    [429, 'RATE_LIMITED'],
    [500, 'NETWORK'],
    [507, 'CAPACITY'],
  ] as const)('maps HTTP %i responses to %s', async (status, code) => {
    const service = new HttpCommunityService('https://api.example', async () => new Response(
      JSON.stringify({ error: 'request failed' }),
      { status },
    ))

    await expect(service.list({ page: 1, pageSize: 12 })).rejects.toMatchObject({ code })
  })

  it('maps network failures and invalid success payloads to NETWORK', async () => {
    const offline = new HttpCommunityService('https://api.example', async () => {
      throw new TypeError('offline')
    })
    await expect(offline.list({ page: 1, pageSize: 12 })).rejects.toMatchObject({ code: 'NETWORK' })

    const malformed = new HttpCommunityService('https://api.example', async () => new Response(
      '{invalid',
      { status: 200 },
    ))
    await expect(malformed.list({ page: 1, pageSize: 12 })).rejects.toMatchObject({ code: 'NETWORK' })
  })

  it('binds the HTTP fetcher to the global object', async () => {
    let receiver: unknown
    const fetcher: typeof fetch = function (this: unknown) {
      receiver = this
      return Promise.resolve(new Response(JSON.stringify({ items: [], total: 0 }), { status: 200 }))
    }
    const service = new HttpCommunityService('https://api.example', fetcher)

    await service.list({ page: 1, pageSize: 12 })

    expect(receiver).toBe(globalThis)
  })

  it('executes the command in every frame on a Haxball host', async () => {
    let capturedDetails: Parameters<ChromeApi['scripting']['executeScript']>[0] | undefined
    const executeScript = vi.fn(async (details: Parameters<ChromeApi['scripting']['executeScript']>[0]) => {
      capturedDetails = details
      return [{ result: { found: true, sent: true } }]
    })
    const api: ChromeApi = {
      tabs: { query: vi.fn(async () => [{ id: 7, url: 'https://www.haxball.com/play' }]) },
      scripting: { executeScript },
    }
    const bridge = new ChromeGameBridge(api)
    expect(await bridge.sendChatCommand('/colors red 0 FF0000 FFFFFF')).toEqual({ ok: true })
    expect(executeScript).toHaveBeenCalledWith(expect.objectContaining({
      target: { tabId: 7, allFrames: true },
      args: ['/colors red 0 FF0000 FFFFFF'],
    }))
    expect(capturedDetails).toBeDefined()
    expect(capturedDetails?.func.toString()).not.toContain('CHAT_INPUT_SELECTOR')
  })

  it('returns NO_HAXBALL_TAB for a non-Haxball host', async () => {
    const executeScript = vi.fn(async () => [])
    const api: ChromeApi = {
      tabs: { query: vi.fn(async () => [{ id: 7, url: 'https://not-haxball.com/play' }]) },
      scripting: { executeScript },
    }
    expect(await new ChromeGameBridge(api).sendChatCommand('/colors red 0 FF0000 FFFFFF'))
      .toEqual({ ok: false, reason: 'NO_HAXBALL_TAB' })
    expect(executeScript).not.toHaveBeenCalled()
  })

  it('returns CHAT_NOT_FOUND when no frame finds the input', async () => {
    const api: ChromeApi = {
      tabs: { query: vi.fn(async () => [{ id: 7, url: 'https://haxball.com/play' }]) },
      scripting: { executeScript: vi.fn(async () => [{ result: { found: false, sent: false } }]) },
    }
    expect(await new ChromeGameBridge(api).sendChatCommand('/colors red 0 FF0000 FFFFFF'))
      .toEqual({ ok: false, reason: 'CHAT_NOT_FOUND' })
  })

  it('uses the WebExtension browser namespace when available', async () => {
    const executeScript = vi.fn(async () => [{ result: { found: true, sent: true } }])
    const api: ChromeApi = {
      tabs: { query: vi.fn(async () => [{ id: 7, url: 'https://www.haxball.com/play' }]) },
      scripting: { executeScript },
    }
    vi.stubGlobal('browser', api)
    vi.stubGlobal('chrome', undefined)

    const bridge = new ChromeGameBridge()
    expect(hasExtensionScripting()).toBe(true)
    expect(await bridge.sendChatCommand('/colors red 0 FF0000 FFFFFF')).toEqual({ ok: true })
    expect(executeScript).toHaveBeenCalledOnce()
  })

  it('falls back to chrome when browser is unavailable', () => {
    const api: ChromeApi = {
      tabs: { query: vi.fn(async () => []) },
      scripting: { executeScript: vi.fn(async () => []) },
    }
    vi.stubGlobal('browser', undefined)
    vi.stubGlobal('chrome', api)

    expect(hasExtensionScripting()).toBe(true)
  })

  it('returns UNEXPECTED when extension execution throws', async () => {
    const api: ChromeApi = {
      tabs: { query: vi.fn(async () => [{ id: 7, url: 'https://haxball.com/play' }]) },
      scripting: { executeScript: vi.fn(async () => { throw new Error('permission denied') }) },
    }
    expect(await new ChromeGameBridge(api).sendChatCommand('/colors red 0 FF0000 FFFFFF'))
      .toEqual({ ok: false, reason: 'UNEXPECTED' })
  })
})
