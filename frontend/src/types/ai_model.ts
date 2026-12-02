export interface AIModelConfig {
  id: number
  name: string
  baseUrl: string
  apiKey: string
  model: string
  isDefault: boolean
  sortOrder: number
  totalTokens: number
  createdAt: string
  updatedAt: string
}

export interface CreateAIModelRequest {
  name: string
  baseUrl: string
  apiKey: string
  model: string
}

export interface UpdateAIModelRequest {
  name: string
  baseUrl: string
  apiKey?: string
  model: string
}
