import type { ShirtUseCaseDependencies } from './application/shirtUseCases'
import { HttpCommunityService } from './infrastructure/community/httpCommunityService'
import { MockCommunityService } from './infrastructure/community/mockCommunityService'
import { ChromeGameBridge, hasExtensionScripting } from './infrastructure/game/chromeGameBridge'
import { ConsoleGameBridge } from './infrastructure/game/consoleGameBridge'
import { LocalStorageFavoritesRepository, LocalStorageShirtRepository } from './infrastructure/storage/localStorageRepositories'

function createCommunityService() {
  if (import.meta.env.VITE_COMMUNITY_BACKEND?.trim() !== 'http') {
    return new MockCommunityService()
  }
  const baseUrl = import.meta.env.VITE_API_BASE_URL?.trim()
  if (!baseUrl) {
    throw new Error('VITE_API_BASE_URL is required when VITE_COMMUNITY_BACKEND=http.')
  }
  return new HttpCommunityService(baseUrl)
}

export const dependencies: ShirtUseCaseDependencies = {
  shirts: new LocalStorageShirtRepository(),
  favorites: new LocalStorageFavoritesRepository(),
  community: createCommunityService(),
  game: hasExtensionScripting() ? new ChromeGameBridge() : new ConsoleGameBridge(),
}
