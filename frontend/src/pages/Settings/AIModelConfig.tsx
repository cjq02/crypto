import { useState, useEffect } from 'react'
import { NavBar, Button, Dialog, Input, Toast, Empty, Popup } from 'antd-mobile'
import { listAIModels, createAIModel, updateAIModel, deleteAIModel, selectAIModel, testAIModel, duplicateAIModel } from '@/api/ai_models.api'
import { useAppBack } from '@/hooks/useAppBack'
import type { AIModelConfig, UpdateAIModelRequest } from '@/types/ai_model'
import { CheckCircleFill, EyeOutline, EyeInvisibleOutline, RedoOutline } from 'antd-mobile-icons'
import './AIModelConfig.css'

export default function AIModelConfigPage() {
  const goBack = useAppBack('/settings')
  const [configs, setConfigs] = useState<AIModelConfig[]>([])
  const [loading, setLoading] = useState(false)
  const [formVisible, setFormVisible] = useState(false)
  const [editingId, setEditingId] = useState<number | null>(null)
  const [form, setForm] = useState({ name: '', baseUrl: '', apiKey: '', model: '' })
  const [testingId, setTestingId] = useState<number | null>(null)
  const [batchTestingName, setBatchTestingName] = useState<string | null>(null)
  const [testResults, setTestResults] = useState<Record<number, { time: number; ok: boolean; message?: string }>>({})
  const [showApiKey, setShowApiKey] = useState(false)

  const fetchList = async () => {
    setLoading(true)
    try {
      const res = await listAIModels()
      setConfigs(res.data || [])
    } catch (e) {
      Toast.show({ content: (e as Error).message })
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => { fetchList() }, [])

  const openCreate = () => {
    setEditingId(null)
    setForm({ name: '', baseUrl: '', apiKey: '', model: '' })
    setFormVisible(true)
  }

  const openEdit = (cfg: AIModelConfig) => {
    setEditingId(cfg.id)
    setForm({ name: cfg.name, baseUrl: cfg.baseUrl, apiKey: '', model: cfg.model })
    setFormVisible(true)
  }

  const handleSave = async () => {
    if (!form.name.trim()) { Toast.show({ content: '请输入名称' }); return }
    if (!form.baseUrl.trim()) { Toast.show({ content: '请输入 API 地址' }); return }
    if (!form.model.trim()) { Toast.show({ content: '请输入模型标识' }); return }
    if (!editingId && !form.apiKey.trim()) { Toast.show({ content: '请输入 API 密钥' }); return }

    setLoading(true)
    try {
      if (editingId) {
        const data: UpdateAIModelRequest = { name: form.name.trim(), baseUrl: form.baseUrl.trim(), model: form.model.trim() }
        if (form.apiKey.trim()) data.apiKey = form.apiKey.trim()
        await updateAIModel(editingId, data)
      } else {
        await createAIModel({ name: form.name.trim(), baseUrl: form.baseUrl.trim(), apiKey: form.apiKey.trim(), model: form.model.trim() })
      }
      setFormVisible(false)
      Toast.show({ content: editingId ? '已更新' : '已添加' })
      fetchList()
    } catch (e) {
      Toast.show({ content: (e as Error).message })
    } finally {
      setLoading(false)
    }
  }

  const handleDelete = (cfg: AIModelConfig) => {
    Dialog.confirm({
      content: `确定删除「${cfg.name}」？`,
      onConfirm: async () => {
        try {
          await deleteAIModel(cfg.id)
          Toast.show({ content: '已删除' })
          fetchList()
        } catch (e) {
          Toast.show({ content: (e as Error).message })
        }
      },
    })
  }

  const handleDuplicate = async (e: React.MouseEvent, cfg: AIModelConfig) => {
    e.stopPropagation()
    try {
      await duplicateAIModel(cfg.id)
      Toast.show({ content: '已复制' })
      fetchList()
    } catch (err) {
      Toast.show({ content: (err as Error).message })
    }
  }

  const handleTest = async (e: React.MouseEvent, cfg: AIModelConfig) => {
    e.stopPropagation()
    setTestingId(cfg.id)
    setTestResults(p => {
      const next = { ...p }
      delete next[cfg.id]
      return next
    })
    const start = performance.now()
    try {
      await testAIModel(cfg.id)
      const elapsed = Math.round(performance.now() - start)
      setTestResults(p => ({ ...p, [cfg.id]: { time: elapsed, ok: true } }))
    } catch (err) {
      const elapsed = Math.round(performance.now() - start)
      const message = (err as Error).message || '测试失败'
      setTestResults(p => ({ ...p, [cfg.id]: { time: elapsed, ok: false, message } }))
      Toast.show({ content: message, duration: 3000 })
    } finally {
      setTestingId(null)
    }
  }

  const handleTestAll = async (name: string, items: AIModelConfig[]) => {
    setBatchTestingName(name)
    for (const cfg of items) {
      setTestResults(p => {
      const next = { ...p }
      delete next[cfg.id]
      return next
    })
    }
    let failedCount = 0
    await Promise.all(items.map(async (cfg) => {
      const start = performance.now()
      try {
        await testAIModel(cfg.id)
        const elapsed = Math.round(performance.now() - start)
        setTestResults(p => ({ ...p, [cfg.id]: { time: elapsed, ok: true } }))
      } catch (err) {
        failedCount += 1
        const elapsed = Math.round(performance.now() - start)
        const message = (err as Error).message || '测试失败'
        setTestResults(p => ({ ...p, [cfg.id]: { time: elapsed, ok: false, message } }))
      }
    }))
    setBatchTestingName(null)
    if (failedCount > 0) {
      Toast.show({ content: `${failedCount} 个模型测试失败，可单独点「测试」查看原因` })
    }
  }

  const handleSelect = async (cfg: AIModelConfig) => {
    if (cfg.isDefault) return
    try {
      await selectAIModel(cfg.id)
      Toast.show({ content: '已切换' })
      fetchList()
    } catch (e) {
      Toast.show({ content: (e as Error).message })
    }
  }

  return (
    <>
      <NavBar onBack={goBack} right={<span style={{ marginRight: -8, display: 'inline-flex' }}><RedoOutline onClick={fetchList} style={{ fontSize: 20, cursor: 'pointer' }} /></span>}>AI 模型配置</NavBar>
      <div className="ai-model-config-page">
        <div className="ai-model-config-header">配置 AI 模型后，系统将使用当前选中的模型分析 K 线行情</div>

        {configs.length === 0 && !loading && (
          <Empty description="暂无模型配置，请添加" />
        )}

        <div className="ai-model-list">
          {Object.entries(
            configs.reduce<Record<string, AIModelConfig[]>>((acc, cfg) => {
              (acc[cfg.name] ??= []).push(cfg)
              return acc
            }, {})
          ).map(([name, items]) => (
            <div key={name} className="ai-model-group">
              <div className="ai-model-group__header">
                <div className="ai-model-group__header-left">
                  <span className="ai-model-group__title">{name}</span>
                  <span className="ai-model-group__count">{items.length}</span>
                </div>
                <Button
                  size="mini"
                  color="primary"
                  fill="none"
                  loading={batchTestingName === name}
                  onClick={() => handleTestAll(name, items)}
                  style={{ fontSize: 12 }}
                >
                  测试全部
                </Button>
              </div>
              {items.map(cfg => (
                <div
                  key={cfg.id}
                  className={`ai-model-card ${cfg.isDefault ? 'ai-model-card--active' : ''}`}
                  onClick={() => handleSelect(cfg)}
                >
                  <div className="ai-model-card__body">
                    <div className="ai-model-card__main">
                      <div className="ai-model-card__header">
                        <span className="ai-model-card__name">{cfg.model}</span>
                        {cfg.isDefault && <CheckCircleFill style={{ color: '#1677ff', fontSize: 16 }} />}
                      </div>
                      <div className="ai-model-card__info">
                        <span className="ai-model-card__baseurl">{cfg.baseUrl}</span>
                        {cfg.apiKey && <span className="ai-model-card__apikey">Key: {cfg.apiKey}</span>}
                      </div>
                      <div className="ai-model-card__token">
                        已消耗: {cfg.totalTokens.toLocaleString()} tokens
                      </div>
                    </div>
                    <div className="ai-model-card__actions">
                      {(() => {
                        const isTesting = testingId === cfg.id || (batchTestingName === name && !testResults[cfg.id])
                        if (isTesting) {
                          return <span className="ai-model-card__test-time ai-model-card__test-time--testing">测试中...</span>
                        }
                        if (testResults[cfg.id]) {
                          return (
                            <span
                              className={`ai-model-card__test-time ${testResults[cfg.id].ok ? 'ai-model-card__test-time--ok' : 'ai-model-card__test-time--fail'}`}
                              title={testResults[cfg.id].message}
                            >
                              {testResults[cfg.id].ok ? '✓' : '✗'} {testResults[cfg.id].time}ms
                            </span>
                          )
                        }
                        return null
                      })()}
                      <div style={{ flex: 1 }} />
                      <Button
                        size="small"
                        color="primary"
                        fill="none"
                        loading={testingId === cfg.id || (!testResults[cfg.id] && batchTestingName === name)}
                        onClick={(e) => handleTest(e, cfg)}
                        style={{ fontSize: 12 }}
                      >
                        测试
                      </Button>
                      <div className="ai-model-card__action-divider" />
                      <Button
                        size="small"
                        fill="none"
                        onClick={(e) => { e.stopPropagation(); openEdit(cfg) }}
                        style={{ fontSize: 12, color: '#666' }}
                      >
                        编辑
                      </Button>
                      <div className="ai-model-card__action-divider" />
                      <Button
                        size="small"
                        fill="none"
                        onClick={(e) => { e.stopPropagation(); handleDuplicate(e, cfg) }}
                        style={{ fontSize: 12, color: '#666' }}
                      >
                        复制
                      </Button>
                      <div className="ai-model-card__action-divider" />
                      <Button
                        size="small"
                        fill="none"
                        onClick={(e) => { e.stopPropagation(); handleDelete(cfg) }}
                        style={{ fontSize: 12, color: '#ff6b6b' }}
                      >
                        删除
                      </Button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          ))}
        </div>

        <div className="ai-model-add-btn">
          <Button block color="primary" onClick={openCreate} style={{ borderRadius: 12, height: 44, fontWeight: 600 }}>
            + 新增模型
          </Button>
        </div>
      </div>

      <Popup
        visible={formVisible}
        onClose={() => setFormVisible(false)}
        position="bottom"
        bodyStyle={{ borderRadius: '16px 16px 0 0', padding: '24px 20px', minHeight: '50vh' }}
      >
        <div style={{ fontSize: 18, fontWeight: 700, marginBottom: 20, color: '#24304f' }}>
          {editingId ? '编辑模型' : '新增模型'}
        </div>
        <div style={{ display: 'grid', gap: 16 }}>
          <div>
            <div className="ai-model-form-label">供应商</div>
            <Input placeholder="如 GPT-4o" value={form.name} onChange={v => setForm(p => ({ ...p, name: v }))} clearable />
          </div>
          <div>
            <div className="ai-model-form-label">Base URL</div>
            <Input placeholder="https://api.openai.com" value={form.baseUrl} onChange={v => setForm(p => ({ ...p, baseUrl: v }))} clearable />
          </div>
          <div>
            <div className="ai-model-form-label">API Key</div>
            <div style={{ position: 'relative' }}>
              <Input
                type={showApiKey ? 'text' : 'password'}
                placeholder={editingId ? '留空则不修改' : '必填'}
                value={form.apiKey}
                onChange={v => setForm(p => ({ ...p, apiKey: v }))}
                clearable
                style={{ paddingRight: 36 }}
              />
              <span
                onClick={() => setShowApiKey(v => !v)}
                style={{ position: 'absolute', right: 8, top: '50%', transform: 'translateY(-50%)', fontSize: 18, color: '#999', cursor: 'pointer' }}
              >
                {showApiKey ? <EyeInvisibleOutline /> : <EyeOutline />}
              </span>
            </div>
          </div>
          <div>
            <div className="ai-model-form-label">模型名</div>
            <Input placeholder="如 gpt-4o" value={form.model} onChange={v => setForm(p => ({ ...p, model: v }))} clearable />
          </div>
        </div>
        <div style={{ marginTop: 24, display: 'grid', gap: 12 }}>
          <Button block color="primary" loading={loading} onClick={handleSave} style={{ borderRadius: 10, height: 44, fontWeight: 600 }}>
            保存
          </Button>
          <Button block fill="none" onClick={() => setFormVisible(false)} style={{ height: 44 }}>
            取消
          </Button>
        </div>
      </Popup>
    </>
  )
}
