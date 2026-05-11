export interface User {
  id: number
  username: string
}

export interface LoginResponse {
  token: string
}

export interface userLoginPayload {
  username: string
  password: string
}