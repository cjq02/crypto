import { del, get, post, put } from '@/utils/request'
import type { AIModelConfig, CreateAIModelRequest, UpdateAIModelRequest } from '@/types/ai_model'

const BASE = '/api/v1/ai-models'

export function listAIModels() {
  return get<AIModelConfig[]>(BASE)
}

export function createAIModel(data: CreateAIModelRequest) {
  return post<AIModelConfig>(BASE, data)
}

export function updateAIModel(id: number, data: UpdateAIModelRequest) {
  return put<AIModelConfig>(`${BASE}/${id}`, data)
}

export function deleteAIModel(id: number) {
  return del(`${BASE}/${id}`)
}

export function selectAIModel(id: number) {
  return post<AIModelConfig>(`${BASE}/${id}/select`)
}

export function testAIModel(id: number) {
  return post<string>(`${BASE}/${id}/test`)
}

export function duplicateAIModel(id: number) {
  return post<AIModelConfig>(`${BASE}/${id}/duplicate`)
}
