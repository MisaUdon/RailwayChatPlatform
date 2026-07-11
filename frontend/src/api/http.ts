import axios from 'axios'

export interface ApiResponse<T> {
  code: number
  message: string
  data: T
  request_id?: string
}

export const http = axios.create({
  baseURL: '/api/v1',
  timeout: 10_000,
})
