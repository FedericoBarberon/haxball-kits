export type AppErrorCode =
  | 'INVALID_INPUT'
  | 'INVALID_STATE'
  | 'UNAUTHORIZED'
  | 'FORBIDDEN'
  | 'NETWORK'
  | 'NOT_FOUND'
  | 'CONFLICT'
  | 'RATE_LIMITED'
  | 'CAPACITY'
  | 'STORAGE'
  | 'GAME'

export class AppError extends Error {
  readonly code: AppErrorCode

  constructor(
    code: AppErrorCode,
    message: string,
    options?: ErrorOptions,
  ) {
    super(message, options)
    this.name = 'AppError'
    this.code = code
  }
}
