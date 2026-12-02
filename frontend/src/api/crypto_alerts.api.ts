import { del, get, post, put } from '@/utils/request'

export interface CryptoAsset {
  id: number
  symbol: string
  baseCurrency: string
  exchangeName: string
  displayName?: string
  buyPrice?: number
  buyTime?: string
  isVisible: boolean
  notifyEnabled: boolean
  sortOrder: number
  isPinned: boolean
  pollIntervalSeconds: number
  lastPrice?: number
  lastCheckedAt?: string
  lastPolledAt?: string
}

export interface CryptoAlert {
  id: number
  userId: number
  assetId: number
  alertType: 'threshold' | 'movement' | 'consecutive_up' | 'consecutive_down' | 'bounce' | 'peak_drop' | 'new_high' | 'new_low' | 'range'
  movementPercent?: number
  movementDirection?: 'up' | 'down' | ''
  windowMinutes?: number
  consecutivePeriods?: number
  reversalPeriods?: number
  windowHours?: number
  asset?: CryptoAsset
  conditionType: 'gte' | 'lte' | 'range'
  targetPrice: number
  minPrice?: number
  maxPrice?: number
  repeatMode: 'once' | 'repeat'
  cooldownMinutes: number
  isEnabled: boolean
  startFromAt?: string
  notificationChannel: 'feishu_app'
  notificationTarget?: string
  remark?: string
  createdAt: string
  updatedAt: string
}

export interface CryptoAlertLog {
  id: number
  alertId: number
  userId: number
  symbol: string
  baseCurrency: string
  triggerPrice: number
  targetPrice: number
  conditionType: 'gte' | 'lte' | 'movement' | 'range'
  notifyStatus: 'success' | 'failed' | 'skipped'
  notifyError?: string
  notificationBody?: string
  triggeredAt: string
  createdAt: string
}

export interface CryptoAlertGroup {
  asset?: CryptoAsset
  symbol: string
  baseCurrency: string
  alerts: CryptoAlert[]
  priceChanges?: PriceChangeItem[]
  streak?: { up: number; down: number }
}

export interface PriceChangeItem {
  windowMinutes: number
  pct: number
}

export interface CryptoAlertPayload {
  alertType?: 'threshold' | 'movement' | 'consecutive_up' | 'consecutive_down' | 'bounce' | 'peak_drop' | 'new_high' | 'new_low' | 'range'
  movementPercent?: number
  movementDirection?: 'up' | 'down' | ''
  windowMinutes?: number
  consecutivePeriods?: number
  reversalPeriods?: number
  windowHours?: number
  symbol: string
  baseCurrency: string
  pollIntervalSeconds: number
  conditionType?: 'gte' | 'lte' | 'range'
  targetPrice?: number
  minPrice?: number
  maxPrice?: number
  repeatMode: 'once' | 'repeat'
  cooldownMinutes: number
  notificationChannel: 'feishu_app'
  notificationTarget?: string
  remark?: string
}

export interface CryptoAssetPayload {
  symbol: string
  baseCurrency: string
  pollIntervalSeconds: number
  exchangeName?: string
  displayName?: string
  buyPrice?: number
  buyTime?: string
  isVisible?: boolean
  notifyEnabled?: boolean
  isPinned?: boolean
}

const BASE = '/api/v1/crypto-alerts'

export function getCryptoAlerts() {
  return get<CryptoAlert[]>(BASE)
}

export function getGroupedCryptoAlerts() {
  return get<CryptoAlertGroup[]>(`${BASE}/grouped`)
}

export function getCryptoAlert(id: number) {
  return get<CryptoAlert>(`${BASE}/${id}`)
}

export function createCryptoAlert(data: CryptoAlertPayload) {
  return post<CryptoAlert>(BASE, data)
}

export function updateCryptoAlert(id: number, data: CryptoAlertPayload) {
  return put<CryptoAlert>(`${BASE}/${id}`, data)
}

export function updateCryptoAlertEnabled(id: number, isEnabled: boolean) {
  return put<CryptoAlert>(`${BASE}/${id}/enabled`, { isEnabled })
}

export function deleteCryptoAlert(id: number) {
  return del(`${BASE}/${id}`)
}

export function getCryptoAlertLogs(id: number) {
  return get<CryptoAlertLog[]>(`${BASE}/${id}/logs`)
}

export function resetCryptoAlertStartFrom(id: number) {
  return put<CryptoAlert>(`${BASE}/${id}/start-from`, {})
}

export function testCryptoAlertNotify(id: number) {
  return post<string>(`${BASE}/${id}/test-notify`, {})
}

export function createCryptoAsset(data: CryptoAssetPayload) {
  return post<CryptoAsset>(`${BASE}/assets`, data)
}

export function updateCryptoAsset(id: number, data: CryptoAssetPayload) {
  return put<CryptoAsset>(`${BASE}/assets/${id}`, data)
}

export function deleteCryptoAsset(id: number) {
  return del(`${BASE}/assets/${id}`)
}

export interface CopyCryptoAssetPayload {
  symbol: string
  baseCurrency: string
}

export function copyCryptoAsset(id: number, data: CopyCryptoAssetPayload) {
  return post<CryptoAsset>(`${BASE}/assets/${id}/copy`, data)
}

export function listCryptoAssets() {
  return get<CryptoAsset[]>(`${BASE}/assets`)
}

export function reorderCryptoAssets(assetIds: number[]) {
  return post(`${BASE}/assets/reorder`, { assetIds })
}

export function notifyAllCryptoAssets(notifyEnabled: boolean) {
  return put(`${BASE}/assets/notify-all`, { notifyEnabled })
}

// System config
const CONFIG_BASE = '/api/v1/system-configs'

export interface SystemConfig {
  id: number
  configKey: string
  configValue: string
  description?: string
}

export function getSystemConfig(key: string) {
  return get<SystemConfig>(`${CONFIG_BASE}/${key}`)
}

export function updateSystemConfig(key: string, configValue: string) {
  return put(`${CONFIG_BASE}/${key}`, { configValue })
}

export interface PricePoint {
  timestamp: number
  price: number
}

export function getCryptoPriceHistory(symbol: string, baseCurrency: string, limit?: number, step?: number) {
  const params = `symbol=${encodeURIComponent(symbol)}&baseCurrency=${encodeURIComponent(baseCurrency)}&limit=${limit || 200}&step=${step || 1}`
  return get<PricePoint[]>(`${BASE}/price-history?${params}`)
}

export interface KlinePoint {
  timestamp: number
  open: number
  high: number
  low: number
  close: number
  volume: number
}

export interface KlineResponse {
  klines: KlinePoint[]
  rsi6?: number
  rsi14?: number
}

export function getCryptoKlines(symbol: string, baseCurrency: string, interval?: string, limit?: number) {
  const params = `symbol=${encodeURIComponent(symbol)}&baseCurrency=${encodeURIComponent(baseCurrency)}&interval=${interval || '5m'}&limit=${limit || 100}`
  return get<KlineResponse>(`${BASE}/klines?${params}`)
}

export interface KlineAnalysisRequest {
  symbol: string
  baseCurrency: string
  interval: string
  klines: KlinePoint[]
  rsi6?: number
  rsi14?: number
  buyPrice?: number
}

export interface KlineAnalysisResponse {
  id?: number
  analysis: string
  createdAt?: string
}

export function analyzeCryptoKlines(data: KlineAnalysisRequest) {
  return post<KlineAnalysisResponse>(`${BASE}/klines/analyze`, data)
}

export interface KlineAnalysisHistoryItem {
  id: number
  chatType: string
  parentId: number
  role: string
  content: string
  sequence: number
  createdAt: string
}

export function listKlineAnalyses(symbol: string, baseCurrency: string) {
  const params = `symbol=${encodeURIComponent(symbol)}&baseCurrency=${encodeURIComponent(baseCurrency)}`
  return get<KlineAnalysisHistoryItem[]>(`${BASE}/klines/analyses?${params}`)
}
