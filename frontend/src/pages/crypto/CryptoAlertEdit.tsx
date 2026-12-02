import { useEffect, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Button, Form, Input, Popup, Selector, Switch, Toast } from 'antd-mobile'
import { CloseOutline } from 'antd-mobile-icons'
import {
  createCryptoAlert,
  getCryptoAlert,
  testCryptoAlertNotify,
  updateCryptoAlert,
  updateCryptoAlertEnabled,
  type CryptoAlertPayload,
} from '@/api/crypto_alerts.api'
import { formatPrice } from '@/utils/formatPrice'
import './Crypto.css'

const alertTypeOptions = [
  { label: '阈值', value: 'threshold' },
  { label: '异动', value: 'movement' },
  { label: '连涨', value: 'consecutive_up' },
  { label: '连跌', value: 'consecutive_down' },
  { label: '触底反弹', value: 'bounce' },
  { label: '冲高回落', value: 'peak_drop' },
  { label: '新高', value: 'new_high' },
  { label: '新低', value: 'new_low' },
  { label: '区间', value: 'range' },
] as const

const conditionOptions = [
  { label: '高于', value: 'gte' },
  { label: '低于', value: 'lte' },
] as const

const repeatOptions = [
  { label: '一次性', value: 'once' },
  { label: '重复', value: 'repeat' },
] as const

type FormValues = {
  alertType: Array<'threshold' | 'movement' | 'consecutive_up' | 'consecutive_down' | 'bounce' | 'peak_drop' | 'new_high' | 'new_low' | 'range'>
  conditionType: Array<'gte' | 'lte' | 'range'>
  targetPrice: string
  minPrice: string
  maxPrice: string
  movementPercent: string
  movementDirection: Array<'up' | 'down' | 'any'>
  windowMinutes: string
  consecutivePeriods: string
  reversalPeriods: string
  windowHours: string
  repeatMode: Array<'once' | 'repeat'>
  cooldownMinutes: string
  remark?: string
}

interface CryptoAlertEditProps {
  alertId?: number
  symbol?: string
  baseCurrency?: string
  visible?: boolean
  onClose?: () => void
}

function pickSingleValue<T extends string>(value: T | T[] | undefined, fallback: T): T {
  if (Array.isArray(value)) {
    return value[0] ?? fallback
  }
  return value ?? fallback
}

export default function CryptoAlertEditPage({
  alertId = 0,
  symbol: propSymbol,
  baseCurrency: propBaseCurrency,
  visible = true,
  onClose,
}: CryptoAlertEditProps) {
  const queryClient = useQueryClient()
  const isEdit = alertId > 0
  const [form] = Form.useForm<FormValues>()
  const [assetSymbol, setAssetSymbol] = useState(propSymbol || '')
  const [assetBaseCurrency, setAssetBaseCurrency] = useState(propBaseCurrency || 'USDT')
  const [assetPollInterval, setAssetPollInterval] = useState(60)
  const [assetLastPrice, setAssetLastPrice] = useState<number | undefined>()

  const detailQuery = useQuery({
    queryKey: ['crypto-alert', alertId],
    queryFn: async () => {
      const res = await getCryptoAlert(alertId)
      if (!res.data) throw new Error(res.message)
      return res.data
    },
    enabled: isEdit && visible,
  })

  useEffect(() => {
    if (!visible) return
    if (!isEdit) {
      setAssetSymbol(propSymbol || '')
      setAssetBaseCurrency(propBaseCurrency || 'USDT')
      setAssetPollInterval(60)
      setAssetLastPrice(undefined)
      form.resetFields()
      form.setFieldsValue({
        alertType: ['threshold'],
        conditionType: ['gte'],
        targetPrice: '',
        minPrice: '',
        maxPrice: '',
        movementPercent: '5',
        movementDirection: ['any'],
        windowMinutes: '5',
        consecutivePeriods: '3',
        reversalPeriods: '1',
        windowHours: '24',
        repeatMode: ['repeat'],
        cooldownMinutes: '10',
        remark: '',
      })
      return
    }
    if (!detailQuery.data) return
    const d = detailQuery.data
    setAssetSymbol(d.asset?.symbol || '')
    setAssetBaseCurrency(d.asset?.baseCurrency || 'USDT')
    setAssetPollInterval(d.asset?.pollIntervalSeconds || 60)
    setAssetLastPrice(d.asset?.lastPrice)
    form.setFieldsValue({
      alertType: [d.alertType || 'threshold'],
      conditionType: [d.conditionType],
      targetPrice: String(d.targetPrice),
      minPrice: d.minPrice != null ? String(d.minPrice) : '',
      maxPrice: d.maxPrice != null ? String(d.maxPrice) : '',
      movementPercent: d.movementPercent != null ? String(d.movementPercent) : '5',
      movementDirection: [d.movementDirection || 'any'],
      windowMinutes: d.windowMinutes != null ? String(d.windowMinutes) : '5',
      consecutivePeriods: d.consecutivePeriods != null ? String(d.consecutivePeriods) : '3',
      reversalPeriods: d.reversalPeriods != null ? String(d.reversalPeriods) : '1',
      windowHours: d.windowHours != null ? String(d.windowHours) : '24',
      repeatMode: [d.repeatMode],
      cooldownMinutes: String(d.cooldownMinutes),
      remark: d.remark || '',
    })
  }, [detailQuery.data, form, isEdit, visible, propSymbol, propBaseCurrency])

  const saveMutation = useMutation({
    mutationFn: async (payload: CryptoAlertPayload) => {
      if (isEdit) {
        return updateCryptoAlert(alertId, payload)
      }
      return createCryptoAlert(payload)
    },
    onSuccess: () => {
      Toast.show({ content: isEdit ? '提醒已更新' : '提醒已创建' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
      onClose?.()
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '保存失败' })
    },
  })

  const enabledMutation = useMutation({
    mutationFn: ({ id, isEnabled }: { id: number; isEnabled: boolean }) => updateCryptoAlertEnabled(id, isEnabled),
    onSuccess: (_, variables) => {
      Toast.show({ content: variables.isEnabled ? '提醒已启用' : '提醒已停用' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
      queryClient.invalidateQueries({ queryKey: ['crypto-alert', alertId] })
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '操作失败' })
    },
  })

  const testMutation = useMutation({
    mutationFn: (id: number) => testCryptoAlertNotify(id),
    onSuccess: () => {
      Toast.show({ content: '测试通知已发送' })
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '发送失败' })
    },
  })

  const handleSubmit = async () => {
    const values = await form.validateFields()
    const cooldownMinutes = Number(values.cooldownMinutes)
    const alertType = pickSingleValue(values.alertType, 'threshold')

    if (!Number.isFinite(cooldownMinutes) || cooldownMinutes < 0) {
      Toast.show({ content: '冷却时间不能小于 0' })
      return
    }

    const symbol = assetSymbol
    if (!symbol) {
      Toast.show({ content: '请先选择币种资产' })
      return
    }

    const base: CryptoAlertPayload = {
      alertType,
      symbol: symbol.toUpperCase(),
      baseCurrency: assetBaseCurrency.toUpperCase(),
      pollIntervalSeconds: assetPollInterval,
      repeatMode: pickSingleValue(values.repeatMode, 'repeat'),
      cooldownMinutes,
      notificationChannel: 'feishu_app',
      remark: values.remark?.trim() || undefined,
    }

    if (alertType === 'movement') {
      const movementPercent = Number(values.movementPercent)
      const windowMinutes = Number(values.windowMinutes)
      if (!Number.isFinite(movementPercent) || movementPercent <= 0 || movementPercent > 100) {
        Toast.show({ content: '异动百分比必须大于 0 且不超过 100' })
        return
      }
      if (!Number.isFinite(windowMinutes) || windowMinutes < 1 || windowMinutes > 1440) {
        Toast.show({ content: '时间窗口必须在 1-1440 分钟' })
        return
      }
      base.movementPercent = movementPercent
      const rawDir = pickSingleValue(values.movementDirection, 'any')
      base.movementDirection = rawDir === 'any' ? '' : rawDir
      base.windowMinutes = windowMinutes
    } else if (alertType === 'consecutive_up' || alertType === 'consecutive_down') {
      const consecutivePeriods = Number(values.consecutivePeriods)
      if (!Number.isFinite(consecutivePeriods) || consecutivePeriods < 2 || consecutivePeriods > 100) {
        Toast.show({ content: '连续周期数必须在 2-100 之间' })
        return
      }
      base.consecutivePeriods = consecutivePeriods
    } else if (alertType === 'bounce' || alertType === 'peak_drop') {
      const consecutivePeriods = Number(values.consecutivePeriods)
      const reversalPeriods = Number(values.reversalPeriods)
      if (!Number.isFinite(consecutivePeriods) || consecutivePeriods < 2 || consecutivePeriods > 100) {
        Toast.show({ content: '连续周期数必须在 2-100 之间' })
        return
      }
      if (!Number.isFinite(reversalPeriods) || reversalPeriods < 1 || reversalPeriods > 100) {
        Toast.show({ content: '反转周期数必须在 1-100 之间' })
        return
      }
      base.consecutivePeriods = consecutivePeriods
      base.reversalPeriods = reversalPeriods
    } else if (alertType === 'new_high' || alertType === 'new_low') {
      const windowHours = Number(values.windowHours)
      if (!Number.isFinite(windowHours) || windowHours < 1 || windowHours > 24) {
        Toast.show({ content: '周期必须在 1-24 小时之间' })
        return
      }
      base.windowHours = windowHours
    } else if (alertType === 'range') {
      const minPrice = Number(values.minPrice)
      const maxPrice = Number(values.maxPrice)
      if (!Number.isFinite(minPrice) || minPrice <= 0) {
        Toast.show({ content: '最低价必须大于 0' })
        return
      }
      if (!Number.isFinite(maxPrice) || maxPrice <= 0) {
        Toast.show({ content: '最高价必须大于 0' })
        return
      }
      if (minPrice >= maxPrice) {
        Toast.show({ content: '最低价必须小于最高价' })
        return
      }
      base.conditionType = 'range'
      base.minPrice = minPrice
      base.maxPrice = maxPrice
    } else {
      const targetPrice = Number(values.targetPrice)
      if (!Number.isFinite(targetPrice) || targetPrice <= 0) {
        Toast.show({ content: '目标价格必须大于 0' })
        return
      }
      base.conditionType = pickSingleValue(values.conditionType, 'gte')
      base.targetPrice = targetPrice
    }

    saveMutation.mutate(base)
  }

  return (
    <Popup
      visible={visible}
      onClose={onClose}
      onMaskClick={onClose}
      position="bottom"
      bodyStyle={{
        width: '100vw',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        background: 'linear-gradient(180deg, #f7f8f3 0%, #edf1ea 100%)',
      }}
    >
      <div className="crypto-alerts-editor">
        <div className="crypto-alerts-editor__header">
          <div className="crypto-alerts-editor__header-copy">
            <span className="crypto-alerts-editor__eyebrow">币价提醒</span>
            <span className="crypto-alerts-editor__title">{isEdit ? '编辑提醒规则' : '新建提醒规则'}</span>
          </div>
          <button className="crypto-alerts-editor__close" onClick={onClose} type="button">
            <CloseOutline />
          </button>
        </div>

        <div className="crypto-alerts-editor__body">
          <div className="crypto-alerts-editor__hero">
            <div className="crypto-alerts-editor__hero-main">
              <div className="crypto-alerts-editor__hero-label">关联资产</div>
              <div className="crypto-alerts-editor__hero-title">
                {assetSymbol || '—'}<em style={{ fontSize: 14, fontWeight: 600, opacity: 0.72 }}> / {assetBaseCurrency || '—'}</em>
                {assetLastPrice != null && (
                  <span className="crypto-alerts-editor__hero-price">
                    {formatPrice(assetLastPrice)} {assetBaseCurrency}
                  </span>
                )}
              </div>
            </div>
          </div>

          <Form
            form={form}
            layout="horizontal"
            className="crypto-alerts-editor__form"
            style={{ '--prefix-width': '82px' } as React.CSSProperties}
            initialValues={{
              alertType: ['threshold'],
              conditionType: ['gte'],
              targetPrice: '',
              movementPercent: '5',
              movementDirection: ['any'],
              windowMinutes: '5',
              consecutivePeriods: '3',
              reversalPeriods: '1',
              windowHours: '24',
              repeatMode: ['repeat'],
              cooldownMinutes: '10',
              remark: '',
            }}
          >
            <div className="crypto-alerts-editor__card">
              <div className="crypto-alerts-editor__card-title">触发条件</div>
              <Form.Item name="alertType" label="提醒类型">
                <Selector options={alertTypeOptions as unknown as { label: string; value: string }[]} columns={2} />
              </Form.Item>

              <Form.Item shouldUpdate noStyle>
                {() => {
                  const alertType = pickSingleValue(form.getFieldValue('alertType'), 'threshold')
                  if (alertType === 'movement') {
                    return (
                      <>
                        <Form.Item name="movementPercent" label="异动幅度" className="crypto-alerts-suffixed-pct" rules={[{ required: true, message: '请输入异动百分比' }]}>
                          <Input placeholder="5" type="number" clearable />
                        </Form.Item>
                        <Form.Item name="movementDirection" label="方向">
                          <Selector
                            options={[
                              { label: '不限', value: 'any' },
                              { label: '涨', value: 'up' },
                              { label: '跌', value: 'down' },
                            ]}
                            columns={3}
                          />
                        </Form.Item>
                        <Form.Item name="windowMinutes" label="时间窗口" className="crypto-alerts-suffixed-min" rules={[{ required: true, message: '请输入时间窗口' }]}>
                          <Input placeholder="5" type="number" clearable />
                        </Form.Item>
                      </>
                    )
                  }
                  if (alertType === 'consecutive_up' || alertType === 'consecutive_down') {
                    return (
                      <Form.Item name="consecutivePeriods" label="连续周期" rules={[{ required: true, message: '请输入连续周期数' }]}>
                        <Input placeholder="3" type="number" clearable />
                      </Form.Item>
                    )
                  }
                  if (alertType === 'bounce') {
                    return (
                      <>
                        <Form.Item name="consecutivePeriods" label="下跌周期" rules={[{ required: true, message: '请输入连跌周期数' }]}>
                          <Input placeholder="3" type="number" clearable />
                        </Form.Item>
                        <Form.Item name="reversalPeriods" label="反弹周期" rules={[{ required: true, message: '请输入反弹周期数' }]}>
                          <Input placeholder="1" type="number" clearable />
                        </Form.Item>
                      </>
                    )
                  }
                  if (alertType === 'peak_drop') {
                    return (
                      <>
                        <Form.Item name="consecutivePeriods" label="上涨周期" rules={[{ required: true, message: '请输入连涨周期数' }]}>
                          <Input placeholder="3" type="number" clearable />
                        </Form.Item>
                        <Form.Item name="reversalPeriods" label="回落周期" rules={[{ required: true, message: '请输入回落周期数' }]}>
                          <Input placeholder="1" type="number" clearable />
                        </Form.Item>
                      </>
                    )
                  }
                  if (alertType === 'new_high' || alertType === 'new_low') {
                    return (
                      <Form.Item name="windowHours" label="周期" className="crypto-alerts-suffixed-hour" rules={[{ required: true, message: '请输入周期（小时）' }]}>
                        <Input placeholder="24" type="number" clearable />
                      </Form.Item>
                    )
                  }
                  if (alertType === 'range') {
                    return (
                      <>
                        <Form.Item name="minPrice" label="最低价" rules={[{ required: true, message: '请输入区间最低价' }]}>
                          <Input placeholder="例如 2" type="number" clearable />
                        </Form.Item>
                        <Form.Item name="maxPrice" label="最高价" rules={[{ required: true, message: '请输入区间最高价' }]}>
                          <Input placeholder="例如 3" type="number" clearable />
                        </Form.Item>
                      </>
                    )
                  }
                  return (
                    <>
                      <Form.Item name="conditionType" label="提醒条件">
                        <Selector options={conditionOptions as unknown as { label: string; value: string }[]} columns={2} />
                      </Form.Item>
                      <Form.Item name="targetPrice" label="目标价格" rules={[{ required: true, message: '请输入目标价格' }]}>
                        <Input placeholder="例如 110000" type="number" clearable />
                      </Form.Item>
                    </>
                  )
                }}
              </Form.Item>

              <Form.Item name="repeatMode" label="重复模式">
                <Selector options={repeatOptions as unknown as { label: string; value: string }[]} columns={2} />
              </Form.Item>

              <Form.Item
                name="cooldownMinutes"
                label="冷却时间"
                className="crypto-alerts-suffixed-min"
                rules={[{ required: true, message: '请输入冷却时间' }]}
              >
                <Input placeholder="60" type="number" clearable />
              </Form.Item>

              <Form.Item name="remark" label="备注">
                <Input placeholder="例如：突破提醒" clearable />
              </Form.Item>
            </div>

            {isEdit && detailQuery.data && (
              <div className="crypto-alerts-editor__card">
                <div className="crypto-alerts-editor__card-title">规则状态</div>
                <Form.Item label="启用提醒">
                  <div className="crypto-alerts-editor__inline-actions">
                    <span className="crypto-alerts-editor__inline-text">
                      {detailQuery.data.isEnabled ? '当前已启用，达到条件会继续检测和提醒' : '当前已停用，不会继续抓价触发提醒'}
                    </span>
                    <Switch
                      checked={detailQuery.data.isEnabled}
                      loading={enabledMutation.isPending}
                      onChange={(value) => enabledMutation.mutate({ id: alertId, isEnabled: value })}
                    />
                  </div>
                </Form.Item>

                <Form.Item label="测试通知">
                  <div className="crypto-alerts-editor__inline-actions">
                    <span className="crypto-alerts-editor__inline-text">
                      立即向当前飞书接收人发送一条测试消息
                    </span>
                    <Button
                      size="small"
                      color="primary"
                      fill="outline"
                      loading={testMutation.isPending}
                      onClick={() => testMutation.mutate(alertId)}
                    >
                      发送测试
                    </Button>
                  </div>
                </Form.Item>
              </div>
            )}
          </Form>
        </div>

        <div className="crypto-alerts-editor__footer">
          <Button
            block
            color="primary"
            size="large"
            className="crypto-alerts-editor__submit"
            loading={saveMutation.isPending}
            onClick={handleSubmit}
          >
            {isEdit ? '保存修改' : '创建提醒'}
          </Button>
        </div>
      </div>
    </Popup>
  )
}
