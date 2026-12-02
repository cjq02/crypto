import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Dialog, Empty, Input, NavBar, Popup, SpinLoading, SwipeAction, Tag, Toast } from 'antd-mobile'
import { AddOutline } from 'antd-mobile-icons'
import dayjs from 'dayjs'
import { useSearchParams } from 'react-router-dom'
import {
  deleteCryptoAlert,
  getCryptoAlertLogs,
  getGroupedCryptoAlerts,
  resetCryptoAlertStartFrom,
  updateCryptoAlert,
  updateCryptoAlertEnabled,
  type CryptoAlert,
  type CryptoAlertGroup,
  type CryptoAlertPayload,
} from '@/api/crypto_alerts.api'
import { useAppBack } from '@/hooks/useAppBack'
import { formatPrice } from '@/utils/formatPrice'
import CryptoAlertEditPage from './CryptoAlertEdit'
import './Crypto.css'

function formatTimeLabel(value?: string) {
  if (!value) return null
  return dayjs(value).format('MM-DD HH:mm')
}

function conditionLabel(conditionType: string) {
  if (conditionType === 'range') return '↕'
  return conditionType === 'lte' ? '≤' : '≥'
}

function movementLabel(alert: CryptoAlert) {
  if (alert.alertType !== 'movement') return null
  const dirLabel = alert.movementDirection === 'up' ? '涨' : alert.movementDirection === 'down' ? '跌' : '异动'
  return `${dirLabel} ≥${alert.movementPercent ?? 0}%（${alert.windowMinutes ?? 0}分钟）`
}

function repeatLabel(repeatMode: string) {
  return repeatMode === 'repeat' ? '重复提醒' : '一次性'
}

function statusTone(alert: CryptoAlert) {
  if (!alert.isEnabled) return 'default'
  if (alert.startFromAt) return 'success'
  return 'primary'
}

function assetSymbol(alert: CryptoAlert) {
  return alert.asset?.symbol || ''
}

function assetBaseCurrency(alert: CryptoAlert) {
  return alert.asset?.baseCurrency || ''
}

export default function CryptoGroupRulesPage() {
  const goBack = useAppBack('/crypto')
  const queryClient = useQueryClient()
  const [searchParams] = useSearchParams()
  const symbol = searchParams.get('symbol') ?? ''
  const baseCurrency = searchParams.get('baseCurrency') ?? ''

  const groupedQuery = useQuery({
    queryKey: ['crypto-alerts', 'grouped'],
    queryFn: async () => {
      const res = await getGroupedCryptoAlerts()
      return res.data ?? []
    },
    refetchInterval: 20000,
  })
  const groups: CryptoAlertGroup[] = groupedQuery.data ?? []
  const group = groups.find(g => g.symbol === symbol && g.baseCurrency === baseCurrency) ?? null

  // Alert edit popup
  const [alertPopupVisible, setAlertPopupVisible] = useState(false)
  const [editingAlertId, setEditingAlertId] = useState<number>(0)
  const [newAlertSymbol, setNewAlertSymbol] = useState<string>('')
  const [newAlertBaseCurrency, setNewAlertBaseCurrency] = useState<string>('USDT')
  const [alertPopupKey, setAlertPopupKey] = useState(0)

  const openCreateAlert = () => {
    setEditingAlertId(0)
    setNewAlertSymbol(symbol)
    setNewAlertBaseCurrency(baseCurrency)
    setAlertPopupKey((v) => v + 1)
    setAlertPopupVisible(true)
  }

  const openEditAlert = (alertId: number) => {
    setEditingAlertId(alertId)
    setAlertPopupVisible(true)
  }

  const closeAlertPopup = () => {
    setAlertPopupVisible(false)
  }

  // Quick edit popup
  const [quickEditVisible, setQuickEditVisible] = useState(false)
  const [quickEditAlert, setQuickEditAlert] = useState<CryptoAlert | null>(null)
  const [quickEditAssetSymbol, setQuickEditAssetSymbol] = useState('')
  const [quickEditAssetBaseCurrency, setQuickEditAssetBaseCurrency] = useState('')
  const [quickEditValue, setQuickEditValue] = useState('')
  const [quickEditWindowMinutes, setQuickEditWindowMinutes] = useState('')
  const [quickEditCondition, setQuickEditCondition] = useState<'gte' | 'lte' | 'range'>('gte')

  const openQuickEdit = (alert: CryptoAlert, sym: string, baseCurr: string) => {
    setQuickEditAlert(alert)
    setQuickEditAssetSymbol(sym)
    setQuickEditAssetBaseCurrency(baseCurr)
    if (alert.alertType === 'movement') {
      setQuickEditValue(String(alert.movementPercent ?? 0))
      setQuickEditWindowMinutes(String(alert.windowMinutes ?? 5))
    } else {
      setQuickEditValue(String(alert.targetPrice))
      setQuickEditCondition(alert.conditionType)
    }
    setQuickEditVisible(true)
  }

  const closeQuickEdit = () => {
    setQuickEditVisible(false)
    setQuickEditAlert(null)
  }

  // Log popup
  const [activeLogAlert, setActiveLogAlert] = useState<CryptoAlert | null>(null)

  const logsQuery = useQuery({
    queryKey: ['crypto-alert-logs', activeLogAlert?.id],
    queryFn: async () => {
      if (!activeLogAlert) return []
      const res = await getCryptoAlertLogs(activeLogAlert.id)
      return res.data ?? []
    },
    enabled: !!activeLogAlert,
  })

  // Mutations
  const deleteAlertMutation = useMutation({
    mutationFn: (id: number) => deleteCryptoAlert(id),
    onSuccess: () => {
      Toast.show({ content: '已删除' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '删除失败' })
    },
  })

  const toggleEnabledMutation = useMutation({
    mutationFn: ({ id, isEnabled }: { id: number; isEnabled: boolean }) => updateCryptoAlertEnabled(id, !isEnabled),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '操作失败' })
    },
  })

  const quickEditMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: CryptoAlertPayload }) => updateCryptoAlert(id, data),
    onSuccess: () => {
      Toast.show({ content: '已更新' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
      closeQuickEdit()
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '更新失败' })
    },
  })

  const resetStartMutation = useMutation({
    mutationFn: (id: number) => resetCryptoAlertStartFrom(id),
    onSuccess: () => {
      Toast.show({ content: '已更新' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '更新失败' })
    },
  })

  const openDeleteAlertConfirm = (alert: CryptoAlert) => {
    const desc = alert.alertType === 'movement'
      ? (movementLabel(alert) ?? '')
      : `${conditionLabel(alert.conditionType)} ${alert.targetPrice} ${assetBaseCurrency(alert)}`
    Dialog.confirm({
      content: `确定删除「${assetSymbol(alert)}/${assetBaseCurrency(alert)} ${desc}」？`,
      onConfirm: () => {
        deleteAlertMutation.mutate(alert.id)
      },
    })
  }

  const handleResetStartFrom = (alert: CryptoAlert) => {
    Dialog.confirm({
      content: '是否确认更新时间？',
      onConfirm: () => resetStartMutation.mutate(alert.id),
    })
  }

  const handleQuickEditSave = () => {
    const alert = quickEditAlert
    if (!alert) return
    const value = Number(quickEditValue)
    if (!Number.isFinite(value) || value <= 0) {
      Toast.show({ content: '请输入有效的数值' })
      return
    }
    const payload: CryptoAlertPayload = {
      alertType: alert.alertType,
      symbol: quickEditAssetSymbol || alert.asset?.symbol || '',
      baseCurrency: quickEditAssetBaseCurrency || alert.asset?.baseCurrency || 'USDT',
      pollIntervalSeconds: alert.asset?.pollIntervalSeconds || 60,
      repeatMode: alert.repeatMode,
      cooldownMinutes: alert.cooldownMinutes,
      notificationChannel: 'feishu_app',
    }
    if (alert.alertType === 'movement') {
      payload.movementPercent = value
      const windowMinutes = Number(quickEditWindowMinutes)
      if (!Number.isFinite(windowMinutes) || windowMinutes < 1 || windowMinutes > 1440) {
        Toast.show({ content: '时间窗口必须在 1-1440 分钟' })
        return
      }
      payload.windowMinutes = windowMinutes
    } else {
      payload.conditionType = quickEditCondition
      payload.targetPrice = value
    }
    quickEditMutation.mutate({ id: alert.id, data: payload })
  }

  return (
    <div style={{ height: '100vh', display: 'flex', flexDirection: 'column', background: '#fff' }}>
      <NavBar onBack={goBack}>
        <span style={{ fontSize: 18, fontWeight: 800, color: '#17333b' }}>
          {symbol}<span style={{ fontSize: 14, fontWeight: 600, color: '#6f817d' }}> / {baseCurrency}</span>
          {group?.asset?.lastPrice != null && (
            <span style={{ marginLeft: 10, fontSize: 18, fontWeight: 800, color: '#0f766e' }}>
              {formatPrice(group.asset.lastPrice)}
            </span>
          )}
        </span>
      </NavBar>

      {groupedQuery.isLoading && (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', flex: 1 }}>
          <SpinLoading />
        </div>
      )}

      {!groupedQuery.isLoading && group && (
        <>
          <div style={{ padding: '8px 16px 0', textAlign: 'right', flexShrink: 0 }}>
            <button
              className="crypto-alerts-symbol-card__add-btn"
              onClick={openCreateAlert}
              type="button"
            >
              <AddOutline fontSize={14} />
              <span>添加提醒</span>
            </button>
          </div>
          <div style={{ padding: '8px 16px 8px', overflowY: 'auto', flex: 1 }}>
            {group.alerts.map((alert) => (
              <SwipeAction
                key={alert.id}
                rightActions={[
                  { key: 'logs', text: '日志', color: 'primary', onClick: () => { setActiveLogAlert(alert) } },
                  { key: 'delete', text: '删除', color: 'danger', onClick: () => { openDeleteAlertConfirm(alert) } },
                ]}
              >
                <div style={{
                  padding: '14px 16px', marginBottom: 8, borderRadius: 14,
                  background: '#f6f8f5',
                  border: '1px solid rgba(18,44,52,0.08)',
                  boxShadow: '0 4px 12px rgba(26,50,45,0.04)',
                }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
                    <span style={{ fontSize: 16, fontWeight: 700, color: '#17333b', cursor: 'pointer' }} onClick={() => openEditAlert(alert.id)}>
                      {alert.alertType === 'movement' && <>{alert.movementDirection === 'up' ? '涨' : alert.movementDirection === 'down' ? '跌' : '异动'} ≥<span className="crypto-alerts-symbol-card__editable" onClick={(e) => { e.stopPropagation(); openQuickEdit(alert, symbol, baseCurrency) }}>{alert.movementPercent ?? 0}%</span>（{alert.windowMinutes ?? 0}分钟）</>}
                      {alert.alertType === 'threshold' && <>{conditionLabel(alert.conditionType)} <span className="crypto-alerts-symbol-card__editable" onClick={(e) => { e.stopPropagation(); openQuickEdit(alert, symbol, baseCurrency) }}>{formatPrice(alert.targetPrice)}</span> {assetBaseCurrency(alert)}</>}
                      {alert.alertType === 'consecutive_up' && <>连涨 ×{alert.consecutivePeriods ?? 2}</>}
                      {alert.alertType === 'consecutive_down' && <>连跌 ×{alert.consecutivePeriods ?? 2}</>}
                      {alert.alertType === 'bounce' && <>触底反弹 跌{alert.consecutivePeriods ?? 3}弹{alert.reversalPeriods ?? 1}</>}
                      {alert.alertType === 'peak_drop' && <>冲高回落 涨{alert.consecutivePeriods ?? 3}跌{alert.reversalPeriods ?? 1}</>}
                      {alert.alertType === 'new_high' && <>{alert.windowHours ?? 24}小时新高</>}
                      {alert.alertType === 'new_low' && <>{alert.windowHours ?? 24}小时新低</>}
                      {alert.alertType === 'range' && <>区间 [{alert.minPrice ?? '?'},{alert.maxPrice ?? '?'}]</>}
                    </span>
                    <Tag color={statusTone(alert)} round onClick={() => {
                      Dialog.confirm({
                        content: alert.isEnabled ? '确定要停用此规则？' : '确定要启用此规则？',
                        onConfirm: () => toggleEnabledMutation.mutate({ id: alert.id, isEnabled: alert.isEnabled }),
                      })
                    }}>
                      {alert.isEnabled ? '启用中' : '已停用'}
                    </Tag>
                  </div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                    <span className="crypto-alerts-chip">{repeatLabel(alert.repeatMode)}</span>
                    <span className="crypto-alerts-chip">冷却 {alert.cooldownMinutes} 分钟</span>
                    {formatTimeLabel(alert.startFromAt) && (
                      <span className="crypto-alerts-chip crypto-alerts-chip--time" onClick={() => handleResetStartFrom(alert)}>
                        起算 {formatTimeLabel(alert.startFromAt)}
                      </span>
                    )}
                    {alert.remark && <span className="crypto-alerts-chip crypto-alerts-chip--remark">{alert.remark}</span>}
                  </div>
                </div>
              </SwipeAction>
            ))}
          </div>
        </>
      )}

      {!groupedQuery.isLoading && !groupedQuery.error && !group && (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', flex: 1 }}>
          <Empty description="未找到该资产" />
        </div>
      )}

      <CryptoAlertEditPage
        key={editingAlertId > 0 ? `edit-${editingAlertId}` : `create-${alertPopupKey}`}
        alertId={editingAlertId}
        symbol={editingAlertId > 0 ? undefined : newAlertSymbol}
        baseCurrency={editingAlertId > 0 ? undefined : newAlertBaseCurrency}
        visible={alertPopupVisible}
        onClose={closeAlertPopup}
      />

      <Popup
        visible={quickEditVisible}
        onClose={closeQuickEdit}
        onMaskClick={closeQuickEdit}
        position="bottom"
        bodyStyle={{ borderTopLeftRadius: 20, borderTopRightRadius: 20, padding: '20px 16px 28px' }}
      >
        {quickEditAlert && (
          <>
            <div style={{ fontSize: 18, fontWeight: 800, color: '#17333b', marginBottom: 16 }}>
              {quickEditAlert.alertType === 'movement' ? '修改异动幅度' : '修改目标价格'}
            </div>

            {quickEditAlert.alertType !== 'movement' && (
              <div style={{ fontSize: 13, fontWeight: 600, color: '#4d6b63', marginBottom: 12 }}>
                {quickEditCondition === 'gte' ? '≥ 高于' : '≤ 低于'} · 仅修改价格
              </div>
            )}

            <div className={quickEditAlert.alertType === 'movement' ? 'crypto-quick-edit-pct' : ''}>
              <Input
                type="number"
                value={quickEditValue}
                onChange={(v) => setQuickEditValue(v)}
                placeholder={quickEditAlert.alertType === 'movement' ? '5' : '例如 110000'}
                style={{
                  background: '#f7faf7', borderRadius: 12, padding: '10px 14px',
                  fontSize: 20, fontWeight: 600, color: '#17333b', border: 'none',
                  width: '100%', boxSizing: 'border-box',
                }}
              />
            </div>
            <div style={{ fontSize: 12, color: '#8aa29a', marginTop: 6 }}>
              {quickEditAlert.alertType === 'movement' ? '百分比（%）' : quickEditAlert.asset?.baseCurrency || 'USDT'}
            </div>

            {quickEditAlert.alertType === 'movement' && (
              <>
                <div style={{ fontSize: 13, fontWeight: 600, color: '#6f817d', marginTop: 16, marginBottom: 8 }}>
                  时间窗口
                </div>
                <div className="crypto-quick-edit-min">
                  <Input
                    type="number"
                    value={quickEditWindowMinutes}
                    onChange={(v) => setQuickEditWindowMinutes(v)}
                    placeholder="5"
                    style={{
                      background: '#f7faf7', borderRadius: 12, padding: '10px 14px',
                      fontSize: 20, fontWeight: 600, color: '#17333b', border: 'none',
                      width: '100%', boxSizing: 'border-box',
                    }}
                  />
                </div>
                <div style={{ fontSize: 12, color: '#8aa29a', marginTop: 6 }}>
                  分钟
                </div>
              </>
            )}

            <Button
              block
              color="primary"
              size="large"
              style={{ borderRadius: 999, marginTop: 20 }}
              loading={quickEditMutation.isPending}
              onClick={handleQuickEditSave}
            >
              保存
            </Button>
          </>
        )}
      </Popup>

      <Popup
        visible={!!activeLogAlert}
        onMaskClick={() => setActiveLogAlert(null)}
        bodyStyle={{ borderTopLeftRadius: 20, borderTopRightRadius: 20, minHeight: '45vh', maxHeight: '78vh' }}
      >
        <div className="crypto-alerts-log-popup">
          <div className="crypto-alerts-log-popup__title">触发日志</div>
          {logsQuery.isLoading && (
            <div className="crypto-alerts-state">
              <SpinLoading />
            </div>
          )}
          {!logsQuery.isLoading && (logsQuery.data?.length ?? 0) === 0 && (
            <Empty description="还没有触发记录" />
          )}
          {!logsQuery.isLoading && (logsQuery.data?.length ?? 0) > 0 && (
            <div className="crypto-alerts-log-list">
              {logsQuery.data?.map((log) => (
                <div key={log.id} className="crypto-alerts-log-item">
                  <div className="crypto-alerts-log-item__top">
                    <Tag color={log.notifyStatus === 'success' ? 'success' : 'danger'} round>
                      {log.notifyStatus === 'success' ? '发送成功' : '发送失败'}
                    </Tag>
                    <span>{dayjs(log.triggeredAt).format('YYYY-MM-DD HH:mm:ss')}</span>
                  </div>
                  <div className="crypto-alerts-log-item__price">{log.notificationBody}</div>
                  {log.notifyError && <div className="crypto-alerts-log-item__error">{log.notifyError}</div>}
                </div>
              ))}
            </div>
          )}
        </div>
      </Popup>
    </div>
  )
}
