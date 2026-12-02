import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Dialog, Empty, ErrorBlock, Form, Input, NavBar, Popup, PullToRefresh, SpinLoading, SwipeAction, Toast } from 'antd-mobile'
import { AddOutline } from 'antd-mobile-icons'
import dayjs from 'dayjs'
import { useNavigate, useLocation } from 'react-router'
import {
  copyCryptoAsset,
  deleteCryptoAsset,
  getGroupedCryptoAlerts,
  getSystemConfig,
  updateSystemConfig,
  type CryptoAsset,
  type CopyCryptoAssetPayload,
} from '@/api/crypto_alerts.api'
import { forwardWithState } from '@/utils/navigation'
import { formatPrice } from '@/utils/formatPrice'
import CryptoAssetEditPage from './CryptoAssetEdit'
import './Crypto.css'

function conditionLabel(conditionType: string) {
  return conditionType === 'lte' ? '≤' : '≥'
}

function formatChangeChip(item: { windowMinutes: number; pct: number }) {
  const dir = item.pct >= 0 ? '↑' : '↓'
  const cls = item.pct >= 0 ? 'change-up' : 'change-down'
  return (
    <span key={item.windowMinutes} className={`crypto-alerts-change-chip ${cls}`}>
      {item.windowMinutes}m {dir}{Math.abs(item.pct).toFixed(1)}%
    </span>
  )
}

export default function CryptoPage() {
  const queryClient = useQueryClient()
  const [assetPopupVisible, setAssetPopupVisible] = useState(false)
  const [editingAsset, setEditingAsset] = useState<CryptoAsset | null>(null)

  const [copyPopupVisible, setCopyPopupVisible] = useState(false)
  const [copySourceAsset, setCopySourceAsset] = useState<CryptoAsset | null>(null)
  const [copyForm] = Form.useForm()

  const [menuVisible, setMenuVisible] = useState(false)

  const navigate = useNavigate()
  const location = useLocation()

  const openAssetList = () => {
    setMenuVisible(false)
    navigate('/crypto/list')
  }

  const openAssetEdit = (asset: CryptoAsset | null) => {
    setEditingAsset(asset)
    setAssetPopupVisible(true)
  }

  const closeAssetPopup = () => {
    setAssetPopupVisible(false)
  }

  const [copyPopupKey, setCopyPopupKey] = useState(0)

  const openCopyPopup = (asset: CryptoAsset) => {
    setCopySourceAsset(asset)
    setCopyPopupKey((k) => k + 1)
    setCopyPopupVisible(true)
  }

  const closeCopyPopup = () => {
    setCopyPopupVisible(false)
    setCopySourceAsset(null)
  }

  const groupedQuery = useQuery({
    queryKey: ['crypto-alerts', 'grouped'],
    queryFn: async () => {
      const res = await getGroupedCryptoAlerts()
      return res.data ?? []
    },
    refetchInterval: 20000,
  })

  const notifyConfigQuery = useQuery({
    queryKey: ['system-config', 'crypto_feishu_notify'],
    queryFn: async () => {
      const res = await getSystemConfig('crypto_feishu_notify')
      return res.data?.configValue === '1'
    },
  })

  const deleteAssetMutation = useMutation({
    mutationFn: (id: number) => deleteCryptoAsset(id),
    onSuccess: () => {
      Toast.show({ content: '资产已删除' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '删除失败' })
    },
  })

  const copyAssetMutation = useMutation({
    mutationFn: ({ id, data }: { id: number; data: CopyCryptoAssetPayload }) => copyCryptoAsset(id, data),
    onSuccess: () => {
      Toast.show({ content: '资产已复制' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
      closeCopyPopup()
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '复制失败' })
    },
  })

  const toggleNotifyConfigMutation = useMutation({
    mutationFn: (value: string) => updateSystemConfig('crypto_feishu_notify', value),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['system-config'] })
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '操作失败' })
    },
  })

  const openDeleteAssetConfirm = (asset: CryptoAsset) => {
    Dialog.confirm({
      content: `确定删除「${asset.symbol}/${asset.baseCurrency}」及其所有提醒规则？`,
      onConfirm: () => {
        deleteAssetMutation.mutate(asset.id)
      },
    })
  }

  const handleCopySubmit = async () => {
    try {
      const values = await copyForm.validateFields()
      if (!copySourceAsset) return
      copyAssetMutation.mutate({
        id: copySourceAsset.id,
        data: {
          symbol: values.symbol.trim().toUpperCase(),
          baseCurrency: values.baseCurrency.trim().toUpperCase(),
        },
      })
    } catch {
      return
    }
  }

  return (
    <div className="crypto-alerts-page">
      <NavBar
        right={
          <span style={{ fontSize: 22, fontWeight: 700, letterSpacing: 2, cursor: 'pointer', padding: '4px 8px' }} onClick={() => setMenuVisible(true)}>
            ···
          </span>
        }
      >
        币价提醒
      </NavBar>

      {notifyConfigQuery.data != null && (
        <div style={{
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
          padding: '6px 18px 0',
        }}>
          <span style={{ fontSize: 11, color: '#8aa29a', fontWeight: 500 }}>
            更新于 {(() => {
              const times = (groupedQuery.data ?? []).map(g => g.asset?.lastCheckedAt).filter(Boolean) as string[]
              if (times.length === 0) return '—'
              const latest = times.sort().pop()!
              return dayjs(latest).format('HH:mm')
            })()}
          </span>
          <span style={{
            display: 'inline-flex', alignItems: 'center', gap: 6,
            fontSize: 12, fontWeight: 500, color: '#5d726d',
          }}>
            <span style={{
              width: 6, height: 6, borderRadius: '50%',
              background: notifyConfigQuery.data ? '#22c55e' : '#ef4444',
              boxShadow: notifyConfigQuery.data ? '0 0 4px rgba(34,197,94,0.5)' : '0 0 4px rgba(239,68,68,0.5)',
            }} />
            推送
          </span>
            </div>
          )}

      <div className="crypto-alerts-shell">
        <PullToRefresh onRefresh={async () => { await groupedQuery.refetch() }}>
        {groupedQuery.isLoading && (
          <div className="crypto-alerts-state">
            <SpinLoading />
          </div>
        )}

        {groupedQuery.error && (
          <ErrorBlock status="default" title="加载失败" description={(groupedQuery.error as Error).message} />
        )}

        {!groupedQuery.isLoading && !groupedQuery.error && (groupedQuery.data ?? []).length === 0 && (
          <div className="crypto-alerts-empty">
            <Empty description="还没有资产，点击右下角 + 创建一个" />
          </div>
        )}

        {!groupedQuery.isLoading && !groupedQuery.error && (groupedQuery.data ?? []).length > 0 && (
          <div className="crypto-alerts-list">
            {(groupedQuery.data ?? []).map((group) => {
              const enabledInGroup = group.alerts.filter((a) => a.isEnabled).length
              const assetInfo = group.asset
              const lastPrice = assetInfo?.lastPrice
              const pollIntervalSeconds = group.asset?.pollIntervalSeconds ?? 60
              return (
                <div key={group.asset?.id ?? `${group.symbol}-${group.baseCurrency}`} className={`crypto-alerts-symbol-card${assetInfo?.isPinned ? ' crypto-alerts-symbol-card--pinned' : ''}`}>
                  <SwipeAction
                    rightActions={[
                      {
                        key: 'copy',
                        text: '复制',
                        color: 'primary',
                        onClick: () => assetInfo && openCopyPopup(assetInfo),
                      },
                      {
                        key: 'edit',
                        text: '编辑',
                        color: 'warning',
                        onClick: () => openAssetEdit(assetInfo ?? null),
                      },
                      {
                        key: 'delete',
                        text: '删除',
                        color: 'danger',
                        onClick: () => assetInfo && openDeleteAssetConfirm(assetInfo),
                      },
                    ]}
                  >
                    <div className="crypto-alerts-symbol-card__header" onClick={() => forwardWithState(navigate, `/crypto/rules?symbol=${group.symbol}&baseCurrency=${group.baseCurrency}`, location)}>
                      <span className="crypto-alerts-symbol-card__symbol">{group.symbol}<em> / {group.baseCurrency}</em></span>
                      <span className="crypto-alerts-symbol-card__price" style={{ cursor: 'pointer' }} onClick={(e) => { e.stopPropagation(); forwardWithState(navigate, `/crypto/kline?symbol=${group.symbol}&baseCurrency=${group.baseCurrency}`, location) }}>
                        {formatPrice(lastPrice)}
                        {group.streak && (group.streak.up > 0 || group.streak.down > 0) && (
                          <span style={{ marginLeft: 6, fontSize: 11, fontWeight: 600 }}>
                            <span style={{ color: '#059669' }}>{group.streak.up}↑</span>
                            <span style={{ color: '#dc2626', marginLeft: 4 }}>{group.streak.down}↓</span>
                          </span>
                        )}
                      </span>
                      <span className="crypto-alerts-symbol-card__summary">
                        {group.alerts.length > 0 ? `${enabledInGroup}/${group.alerts.length} ${pollIntervalSeconds}秒` : `${pollIntervalSeconds}秒`}
                      </span>
                    </div>
                  </SwipeAction>

                  {(() => {
                    const bp = assetInfo?.buyPrice
                    const lp = lastPrice
                    if (bp == null || bp <= 0 || lp == null) return null
                    const pnl = (lp - bp) / bp * 100
                    const color = pnl >= 0 ? '#059669' : '#dc2626'
                    const sign = pnl >= 0 ? '+' : ''
                    const bt = assetInfo?.buyTime
                    return (
                      <div className="crypto-alerts-symbol-card__cost">
                        <span>成本 {formatPrice(bp)}</span>
                        <span style={{ color, fontWeight: 600, marginLeft: 6 }}>
                          {sign}{pnl.toFixed(2)}%
                        </span>
                        {bt && <span className="crypto-alerts-symbol-card__buytime">{dayjs(bt).format('MM-DD HH:mm')}</span>}
                      </div>
                    )
                  })()}

                  {group.priceChanges && group.priceChanges.length > 0 && (
                    <div className="crypto-alerts-symbol-card__changes">
                      {group.priceChanges.map(formatChangeChip)}
                    </div>
                  )}

                  <div className="crypto-alerts-symbol-card__collapsed">
                    {group.alerts.filter((a) => a.isEnabled).length > 0 ? (
                      group.alerts.filter((a) => a.isEnabled).sort((a, b) => {
                        if (a.alertType !== b.alertType) return a.alertType === 'threshold' ? -1 : a.alertType === 'range' ? 0 : 1
                        if (a.alertType === 'threshold') return a.targetPrice - b.targetPrice
                        if (a.alertType === 'range') return (a.minPrice ?? 0) - (b.minPrice ?? 0)
                        return (a.movementPercent ?? 0) - (b.movementPercent ?? 0)
                      }).map((alert) => (
                        <span key={alert.id} className="crypto-alerts-chip crypto-alerts-chip-rule" style={{ cursor: 'pointer' }} onClick={() => forwardWithState(navigate, `/crypto/rules?symbol=${group.symbol}&baseCurrency=${group.baseCurrency}`, location)}>
                          {alert.alertType === 'movement' && `${alert.movementDirection === 'up' ? '涨' : alert.movementDirection === 'down' ? '跌' : '异动'} ≥${alert.movementPercent ?? 0}%(${alert.windowMinutes ?? 0}分钟)`}
                          {alert.alertType === 'threshold' && `${conditionLabel(alert.conditionType)}${formatPrice(alert.targetPrice)}`}
                          {alert.alertType === 'consecutive_up' && `连涨×${alert.consecutivePeriods ?? 2}`}
                          {alert.alertType === 'consecutive_down' && `连跌×${alert.consecutivePeriods ?? 2}`}
                          {alert.alertType === 'bounce' && `触底反弹 跌${alert.consecutivePeriods ?? 3}弹${alert.reversalPeriods ?? 1}`}
                          {alert.alertType === 'peak_drop' && `冲高回落 涨${alert.consecutivePeriods ?? 3}跌${alert.reversalPeriods ?? 1}`}
                          {alert.alertType === 'new_high' && `${alert.windowHours ?? 24}h新高`}
                          {alert.alertType === 'new_low' && `${alert.windowHours ?? 24}h新低`}
                          {alert.alertType === 'range' && `↕${alert.minPrice ?? '?'}~${alert.maxPrice ?? '?'}`}
                        </span>
                      ))
                    ) : (
                      <span className="crypto-alerts-chip" style={{ cursor: 'pointer', background: 'rgba(107,114,128,0.1)', color: '#6b7280' }} onClick={() => forwardWithState(navigate, `/crypto/rules?symbol=${group.symbol}&baseCurrency=${group.baseCurrency}`, location)}>
                        规则已停用
                      </span>
                    )}
                  </div>
                </div>
              )
            })}
          </div>
        )}
        </PullToRefresh>
      </div>

      <div
        className="crypto-alerts-fab"
        onClick={() => openAssetEdit(null)}
      >
        <AddOutline fontSize={22} />
      </div>

      <Popup
        visible={copyPopupVisible}
        onClose={closeCopyPopup}
        onMaskClick={closeCopyPopup}
        position="bottom"
        bodyStyle={{ borderTopLeftRadius: 20, borderTopRightRadius: 20, padding: '20px 16px 28px' }}
      >
        <div style={{ fontSize: 18, fontWeight: 800, color: '#17333b', marginBottom: 16 }}>
          复制资产
        </div>
        {copySourceAsset && (
          <div style={{ fontSize: 13, color: '#6f817d', marginBottom: 16 }}>
            将「{copySourceAsset.symbol}/{copySourceAsset.baseCurrency}」的提醒规则复制到新币种
          </div>
        )}
        <Form
          key={copyPopupKey}
          form={copyForm}
          layout="horizontal"
          style={{ '--prefix-width': '72px' } as React.CSSProperties}
          initialValues={{
            symbol: '',
            baseCurrency: copySourceAsset?.baseCurrency || 'USDT',
          }}
        >
          <Form.Item
            name="symbol"
            label="币种"
            rules={[{ required: true, message: '请输入币种，例如 BTC' }]}
          >
            <Input placeholder="BTC / ETH" clearable />
          </Form.Item>
          <Form.Item
            name="baseCurrency"
            label="计价币"
            rules={[{ required: true, message: '请输入计价币种，例如 USDT' }]}
          >
            <Input placeholder="USDT" clearable />
          </Form.Item>
        </Form>
        <Button
          block
          color="primary"
          size="large"
          style={{ borderRadius: 999, marginTop: 16 }}
          loading={copyAssetMutation.isPending}
          onClick={handleCopySubmit}
        >
          确认复制
        </Button>
      </Popup>

      <Popup
        visible={menuVisible}
        onMaskClick={() => setMenuVisible(false)}
        onClose={() => setMenuVisible(false)}
        position="bottom"
        bodyStyle={{ borderTopLeftRadius: 20, borderTopRightRadius: 20, padding: '8px 0 calc(16px + env(safe-area-inset-bottom, 0))' }}
      >
        <div
          style={{ padding: '14px 20px', fontSize: 16, fontWeight: 600, color: '#17333b', cursor: 'pointer' }}
          onClick={openAssetList}
        >
          货币列表
        </div>
        <div
          style={{ padding: '14px 20px', fontSize: 16, fontWeight: 600, color: '#17333b', cursor: 'pointer' }}
          onClick={() => {
            setMenuVisible(false)
            const cur = notifyConfigQuery.data ?? true
            Dialog.confirm({
              content: `确定要${cur ? '关闭' : '开启'}飞书通知？`,
              onConfirm: () => toggleNotifyConfigMutation.mutate(cur ? '0' : '1'),
            })
          }}
        >
          {notifyConfigQuery.data ?? true ? '关闭通知' : '开启通知'}
        </div>
        <div
          style={{ padding: '14px 20px', fontSize: 16, fontWeight: 600, color: '#17333b', cursor: 'pointer' }}
          onClick={() => {
            setMenuVisible(false)
            navigate('/settings')
          }}
        >
          设置
        </div>
        <div
          style={{ padding: '14px 20px', fontSize: 16, fontWeight: 600, color: '#17333b', cursor: 'pointer' }}
          onClick={() => setMenuVisible(false)}
        >
          关闭
        </div>
      </Popup>

      <CryptoAssetEditPage
        key={editingAsset ? `asset-${editingAsset.id}` : 'asset-new'}
        asset={editingAsset}
        visible={assetPopupVisible}
        onClose={closeAssetPopup}
      />
    </div>
  )
}
