import { useEffect, useState } from 'react'
import dayjs from 'dayjs'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Button, DatePicker, Form, Input, Popup, Switch, Toast } from 'antd-mobile'
import { CloseOutline } from 'antd-mobile-icons'
import { createCryptoAsset, updateCryptoAsset, type CryptoAsset, type CryptoAssetPayload } from '@/api/crypto_alerts.api'
import './Crypto.css'

interface CryptoAssetEditProps {
  asset: CryptoAsset | null
  visible?: boolean
  onClose?: () => void
}

export default function CryptoAssetEditPage({ asset, visible = true, onClose }: CryptoAssetEditProps) {
  const queryClient = useQueryClient()
  const isEdit = asset != null
  const [form] = Form.useForm()
  const [buyTime, setBuyTime] = useState<Date | null>(null)
  const [buyTimePickerVisible, setBuyTimePickerVisible] = useState(false)

  useEffect(() => {
    if (!visible) return
    if (!asset) {
      form.resetFields()
      form.setFieldsValue({
        symbol: '',
        baseCurrency: 'USDT',
        pollIntervalSeconds: '60',
        exchangeName: 'gate',
        isVisible: true,
        isPinned: false,
        notifyEnabled: true,
        buyPrice: '',
      })
      setBuyTime(null)
      return
    }
    form.setFieldsValue({
      symbol: asset.symbol || '',
      baseCurrency: asset.baseCurrency || 'USDT',
      pollIntervalSeconds: String(asset.pollIntervalSeconds || 60),
      exchangeName: asset.exchangeName || 'gate',
      isVisible: asset.isVisible ?? true,
      isPinned: asset.isPinned ?? false,
      notifyEnabled: asset.notifyEnabled ?? true,
      buyPrice: asset.buyPrice != null ? String(asset.buyPrice) : '',
    })
    setBuyTime(asset.buyTime ? new Date(asset.buyTime) : null)
  }, [asset, form, visible])

  const saveMutation = useMutation({
    mutationFn: async (values: { symbol: string; baseCurrency: string; pollIntervalSeconds: string; exchangeName: string; isVisible: boolean; isPinned: boolean; notifyEnabled: boolean; buyPrice: string }) => {
      const payload: CryptoAssetPayload = {
        symbol: values.symbol.trim().toUpperCase(),
        baseCurrency: values.baseCurrency.trim().toUpperCase(),
        pollIntervalSeconds: Number(values.pollIntervalSeconds),
        exchangeName: values.exchangeName.trim() || undefined,
        isVisible: values.isVisible,
        isPinned: values.isPinned,
        notifyEnabled: values.notifyEnabled,
        buyPrice: values.buyPrice ? Number(values.buyPrice) : undefined,
        buyTime: buyTime ? buyTime.toISOString() : undefined,
      }
      if (isEdit) {
        return updateCryptoAsset(asset!.id, payload)
      }
      return createCryptoAsset(payload)
    },
    onSuccess: () => {
      Toast.show({ content: isEdit ? '资产已更新' : '资产已创建' })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
      queryClient.invalidateQueries({ queryKey: ['crypto-assets'] })
      onClose?.()
    },
    onError: (error) => {
      Toast.show({ content: (error as Error).message || '保存失败' })
    },
  })

  const handleSubmit = async () => {
    const values = await form.validateFields()
    const pollIntervalSeconds = Number(values.pollIntervalSeconds)
    if (!Number.isFinite(pollIntervalSeconds) || pollIntervalSeconds < 10) {
      Toast.show({ content: '轮询频率不能小于 10 秒' })
      return
    }
    saveMutation.mutate(values)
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
            <span className="crypto-alerts-editor__eyebrow">资产配置</span>
            <span className="crypto-alerts-editor__title">{isEdit ? '编辑币种资产' : '新建币种资产'}</span>
          </div>
          <button className="crypto-alerts-editor__close" onClick={onClose} type="button">
            <CloseOutline />
          </button>
        </div>

        <div className="crypto-alerts-editor__body">
          <Form
            form={form}
            layout="horizontal"
            style={{ '--prefix-width': '72px' } as React.CSSProperties}
          >
            <div className="crypto-alerts-editor__card">
              <div className="crypto-alerts-editor__card-title">基本信息</div>
              <div className="crypto-alerts-editor__card-desc">
                同一种币种的多个提醒会复用同一条资产记录，便于统一管理行情源和轮询策略。
              </div>
              <Form.Item
                name="symbol"
                label="币种"
                rules={[{ required: true, message: '请输入币种，例如 BTC' }]}
              >
                <Input placeholder="NEAR / BTC / ETH" clearable />
              </Form.Item>

              <Form.Item
                name="baseCurrency"
                label="计价币"
                rules={[{ required: true, message: '请输入计价币种，例如 USDT' }]}
              >
                <Input placeholder="USDT / FDUSD" clearable />
              </Form.Item>

              <Form.Item
                name="pollIntervalSeconds"
                label="轮询频率"
                className="crypto-alerts-suffixed-sec"
                rules={[{ required: true, message: '请输入轮询频率' }]}
              >
                <Input placeholder="60" type="number" clearable />
              </Form.Item>

              <Form.Item
                name="exchangeName"
                label="交易所"
              >
                <Input placeholder="gate" clearable />
              </Form.Item>

              <Form.Item
                name="buyPrice"
                label="买入价"
              >
                <Input placeholder="0.0" type="number" clearable />
              </Form.Item>

              <Form.Item label="买入时间">
                <div className="crypto-asset-buytime" onClick={() => setBuyTimePickerVisible(true)}>
                  <span>{buyTime ? dayjs(buyTime).format('YYYY-MM-DD HH:mm') : '未设置'}</span>
                  <span className="crypto-asset-buytime__action">选择</span>
                </div>
              </Form.Item>
            </div>

            {isEdit && (
              <div className="crypto-alerts-editor__card">
                <div className="crypto-alerts-editor__card-title">显示设置</div>
                <Form.Item
                  name="isVisible"
                  label="显示"
                  trigger="onChange"
                  valuePropName="checked"
                >
                  <Switch />
                </Form.Item>

                <Form.Item
                  name="notifyEnabled"
                  label="飞书通知"
                  trigger="onChange"
                  valuePropName="checked"
                >
                  <Switch />
                </Form.Item>

                <Form.Item
                  name="isPinned"
                  label="置顶"
                  trigger="onChange"
                  valuePropName="checked"
                >
                  <Switch />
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
            {isEdit ? '保存修改' : '创建资产'}
          </Button>
        </div>
      </div>

      <DatePicker
        visible={buyTimePickerVisible}
        value={buyTime ?? new Date()}
        precision="minute"
        onConfirm={(val) => {
          setBuyTime(val)
          setBuyTimePickerVisible(false)
        }}
        onCancel={() => setBuyTimePickerVisible(false)}
      />
    </Popup>
  )
}
