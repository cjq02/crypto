import { useCallback, useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Empty, NavBar, SpinLoading, Tag, Toast } from 'antd-mobile'
import { useNavigate } from 'react-router'
import {
  listCryptoAssets,
  reorderCryptoAssets,
  type CryptoAsset,
} from '@/api/crypto_alerts.api'
import { formatPrice } from '@/utils/formatPrice'
import CryptoAssetEditPage from './CryptoAssetEdit'
import './Crypto.css'

type DragState = {
  assetId: number
  activeIndex: number
  pointerId: number
  insertIndex: number
}

interface CryptoAssetListProps {
  visible?: boolean
  onClose?: () => void
}

export default function CryptoAssetListPage({ visible = true, onClose }: CryptoAssetListProps) {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const handleClose = onClose || (() => navigate(-1))
  const [orderedAssets, setOrderedAssets] = useState<CryptoAsset[]>([])
  const [dragState, setDragState] = useState<DragState | null>(null)
  const [isSavingOrder, setIsSavingOrder] = useState(false)
  const [editAsset, setEditAsset] = useState<CryptoAsset | null>(null)
  const [editVisible, setEditVisible] = useState(false)
  const itemRefs = useRef<Map<number, HTMLDivElement>>(new Map())
  const containerRef = useRef<HTMLDivElement>(null)
  const isDraggingRef = useRef(false)

  const assetsQuery = useQuery({
    queryKey: ['crypto-assets'],
    queryFn: async () => {
      const res = await listCryptoAssets()
      return res.data ?? []
    },
    enabled: visible,
  })

  useEffect(() => {
    if (assetsQuery.data) {
      setOrderedAssets(assetsQuery.data)
    }
  }, [assetsQuery.data])

  const reorderMutation = useMutation({
    mutationFn: (assetIds: number[]) => reorderCryptoAssets(assetIds),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['crypto-assets'] })
      queryClient.invalidateQueries({ queryKey: ['crypto-alerts'] })
    },
    onError: () => {
      Toast.show({ content: '排序保存失败' })
      if (assetsQuery.data) setOrderedAssets(assetsQuery.data)
    },
  })

  const persistOrder = useCallback(async (next: CryptoAsset[]) => {
    setIsSavingOrder(true)
    try {
      await reorderMutation.mutateAsync(next.map((a) => a.id))
      Toast.show({ content: '排序已保存' })
    } finally {
      setIsSavingOrder(false)
    }
  }, [reorderMutation])

  const moveAsset = useCallback((list: CryptoAsset[], from: number, to: number) => {
    const next = [...list]
    const [moved] = next.splice(from, 1)
    next.splice(to, 0, moved)
    return next
  }, [])

  const handleDragStart = useCallback((assetId: number, pointerId: number, el: HTMLElement) => {
    const index = orderedAssets.findIndex((a) => a.id === assetId)
    if (index < 0) return
    isDraggingRef.current = true
    el.setPointerCapture(pointerId)
    setDragState({ assetId, activeIndex: index, pointerId, insertIndex: index })
  }, [orderedAssets])

  const handleDragMove = useCallback((clientY: number) => {
    setDragState((prev) => {
      if (!prev) return prev
      let newInsert = prev.activeIndex
      for (let i = 0; i < orderedAssets.length; i++) {
        const el = itemRefs.current.get(orderedAssets[i].id)
        if (!el) continue
        const rect = el.getBoundingClientRect()
        const mid = rect.top + rect.height / 2
        if (i < prev.activeIndex) {
          if (clientY < mid) { newInsert = i; break }
        } else if (i > prev.activeIndex) {
          if (clientY > mid) { newInsert = i }
        }
      }
      return newInsert === prev.insertIndex ? prev : { ...prev, insertIndex: newInsert }
    })
  }, [orderedAssets])

  const handleDragEnd = useCallback(() => {
    isDraggingRef.current = false
    const current = dragState
    if (current && current.insertIndex !== current.activeIndex) {
      const next = moveAsset(orderedAssets, current.activeIndex, current.insertIndex)
      setOrderedAssets(next)
      persistOrder(next)
    }
    setDragState(null)
  }, [dragState, orderedAssets, moveAsset, persistOrder])

  const openEdit = (asset: CryptoAsset) => {
    setEditAsset(asset)
    setEditVisible(true)
  }

  const closeEdit = () => {
    setEditVisible(false)
    setEditAsset(null)
  }


  return (
    <>
      <div style={{
        display: visible ? 'flex' : 'none',
        flexDirection: 'column',
        position: 'fixed', inset: 0, zIndex: 100,
        background: 'linear-gradient(180deg, #f7f8f3 0%, #edf1ea 100%)',
        paddingTop: 'env(safe-area-inset-top, 0)',
      }}>
        <NavBar onBack={handleClose} right={<span onClick={handleClose} style={{ fontSize: 20, cursor: 'pointer', color: '#17333b', padding: '4px 8px' }}>✕</span>}>
          货币列表
        </NavBar>

        <div ref={containerRef} style={{ flex: 1, overflowY: 'auto', padding: '50px 16px 100px' }}>
          {assetsQuery.isLoading && (
            <div className="crypto-alerts-state"><SpinLoading /></div>
          )}
          {!assetsQuery.isLoading && orderedAssets.length === 0 && (
            <div className="crypto-alerts-empty"><Empty description="还没有资产" /></div>
          )}
          {orderedAssets.map((asset, index) => {
            const isItemDragging = dragState?.assetId === asset.id
            const showInsertBefore = !isItemDragging && dragState && dragState.insertIndex === index && index < dragState.activeIndex
            const showInsertAfter = !isItemDragging && dragState && dragState.insertIndex === index && index >= dragState.activeIndex

            return (
              <div key={asset.id}>
                {showInsertBefore && <div style={{ height: 3, borderRadius: 2, background: '#2196f3', margin: '6px 0', boxShadow: '0 0 8px rgba(33,150,243,0.4)' }} />}
                <div
                  ref={(el) => { if (el) itemRefs.current.set(asset.id, el); else itemRefs.current.delete(asset.id) }}
                  onClick={() => !isDraggingRef.current && openEdit(asset)}
                  style={{
                    display: 'flex', alignItems: 'center', gap: 12,
                    padding: '14px 16px', borderRadius: 18,
                    background: isItemDragging
                      ? 'rgba(255,255,255,0.95)'
                      : asset.isVisible
                        ? 'rgba(255,255,255,0.88)'
                        : 'rgba(245, 243, 240, 0.7)',
                    border: '1px solid rgba(18,44,52,0.06)',
                    boxShadow: isItemDragging
                      ? '0 16px 40px rgba(0,0,0,0.16), 0 4px 12px rgba(0,0,0,0.08)'
                      : '0 6px 18px rgba(26,50,45,0.06)',
                    marginTop: index === 0 ? 0 : 10,
                    cursor: 'pointer',
                    transform: isItemDragging ? 'scale(1.02)' : 'none',
                    transition: isItemDragging ? 'none' : 'transform 0.15s, box-shadow 0.15s',
                    userSelect: 'none',
                  }}
                >
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div style={{ fontSize: 17, fontWeight: 800, color: '#17333b' }}>
                      {asset.symbol}<span style={{ fontSize: 14, fontWeight: 600, color: '#6f817d' }}> / {asset.baseCurrency}</span>
                      {asset.isPinned && <Tag color="warning" fill="outline" round style={{ marginLeft: 8, fontSize: 11 }}>置顶</Tag>}
                    </div>
                    {asset.lastPrice != null && (
                      <div style={{ fontSize: 13, color: '#0f766e', fontWeight: 600, marginTop: 4 }}>
                        {formatPrice(asset.lastPrice)} {asset.baseCurrency}
                      </div>
                    )}
                  </div>

                  <div
                    onPointerDown={(e) => {
                      e.stopPropagation()
                      handleDragStart(asset.id, e.pointerId, e.currentTarget as HTMLElement)
                    }}
                    onPointerMove={(e) => {
                      if (dragState?.assetId === asset.id) {
                        handleDragMove(e.clientY)
                      }
                    }}
                    onPointerUp={() => {
                      if (dragState?.assetId === asset.id) handleDragEnd()
                    }}
                    onPointerCancel={() => {
                      if (dragState?.assetId === asset.id) setDragState(null)
                    }}
                    style={{
                      fontSize: 20, color: '#b0c4bc', padding: '8px 4px',
                      cursor: 'grab', touchAction: 'none',
                      letterSpacing: -4,
                    }}
                  >
                    ⋮⋮
                  </div>
                </div>
                {showInsertAfter && <div style={{ height: 3, borderRadius: 2, background: '#2196f3', margin: '6px 0', boxShadow: '0 0 8px rgba(33,150,243,0.4)' }} />}
              </div>
            )
          })}

          {isSavingOrder && (
            <div style={{ position: 'fixed', top: 60, left: 0, right: 0, zIndex: 110, textAlign: 'center', pointerEvents: 'none' }}>
              <span style={{ background: 'rgba(0,0,0,0.75)', color: '#fff', fontSize: 12, padding: '6px 16px', borderRadius: 999 }}>
                正在保存排序…
              </span>
            </div>
          )}
        </div>
      </div>

      <CryptoAssetEditPage
        key={editAsset ? `asset-${editAsset.id}` : 'asset-new'}
        asset={editAsset}
        visible={editVisible}
        onClose={closeEdit}
      />
    </>
  )
}
