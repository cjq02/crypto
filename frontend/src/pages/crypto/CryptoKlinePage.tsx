import { useEffect, useMemo, useRef, useState } from 'react'
import { useQuery, useMutation } from '@tanstack/react-query'
import { NavBar, Toast } from 'antd-mobile'
import { createChart as createLightweightChart, CandlestickSeries, HistogramSeries, type IChartApi, type ISeriesApi, type IPriceLine, type CandlestickData, type HistogramData, type MouseEventParams } from 'lightweight-charts'
import dayjs from 'dayjs'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { useSearchParams } from 'react-router-dom'
import { getCryptoKlines, getCryptoPriceHistory, analyzeCryptoKlines, listKlineAnalyses, getGroupedCryptoAlerts, type CryptoAlertGroup } from '@/api/crypto_alerts.api'
import { useAppBack } from '@/hooks/useAppBack'
import { formatPrice, renderPnlBadge } from '@/utils/formatPrice'
import './Crypto.css'

export default function CryptoKlinePage() {
  const goBack = useAppBack('/crypto')
  const [searchParams] = useSearchParams()
  const symbol = searchParams.get('symbol') ?? ''
  const baseCurrency = searchParams.get('baseCurrency') ?? ''

  const [view, setView] = useState<'chart' | 'list'>('chart')
  const [klineInterval, setKlineInterval] = useState('5m')

  const chartRef = useRef<HTMLDivElement>(null)
  const chartApiRef = useRef<IChartApi | null>(null)
  const candleSeriesRef = useRef<ISeriesApi<'Candlestick'> | null>(null)
  const volumeSeriesRef = useRef<ISeriesApi<'Histogram'> | null>(null)
  const buyPriceLineRef = useRef<IPriceLine | null>(null)
  const tooltipRef = useRef<HTMLDivElement>(null)
  const crosshairHandlerRef = useRef<((param: MouseEventParams) => void) | null>(null)

  // Reset view/interval when symbol changes
  useEffect(() => {
    if (!symbol) return
    setView('chart')
    setKlineInterval('5m')
    setAiAnalysis('')
    setAiAnalysisTime('')
    setAiAnalysisId(null)
  }, [symbol])

  const groupedQuery = useQuery({
    queryKey: ['crypto-alerts', 'grouped'],
    queryFn: async () => {
      const res = await getGroupedCryptoAlerts()
      return res.data ?? []
    },
  })
  const groups: CryptoAlertGroup[] = groupedQuery.data ?? []

  const asset = groups.find(g => g.symbol === symbol && g.baseCurrency === baseCurrency)?.asset
  const pollMs = 60000

  const priceHistoryQuery = useQuery({
    queryKey: ['crypto-price-history', symbol, baseCurrency],
    queryFn: async () => {
      const res = await getCryptoPriceHistory(symbol, baseCurrency, 200, 1)
      return res.data ?? []
    },
    enabled: symbol !== '' && baseCurrency !== '' && view === 'list',
  })

  const klineQuery = useQuery({
    queryKey: ['crypto-klines', symbol, baseCurrency, klineInterval],
    queryFn: async () => {
      const res = await getCryptoKlines(symbol, baseCurrency, klineInterval, 100)
      return res.data ?? null
    },
    enabled: symbol !== '' && baseCurrency !== '' && view === 'chart',
    refetchInterval: pollMs,
  })

  const rangeHighLow = useMemo(() => {
    const klines = klineQuery.data?.klines
    if (!klines?.length) return null
    let high = -Infinity
    let low = Infinity
    for (const k of klines) {
      if (k.high > high) high = k.high
      if (k.low < low) low = k.low
    }
    return { high, low }
  }, [klineQuery.data])

  const analysesQuery = useQuery({
    queryKey: ['crypto-kline-analyses', symbol, baseCurrency],
    queryFn: async () => {
      const res = await listKlineAnalyses(symbol, baseCurrency)
      return res.data ?? []
    },
    enabled: symbol !== '' && baseCurrency !== '' && view === 'chart',
    refetchInterval: pollMs,
  })

  const [aiAnalysis, setAiAnalysis] = useState('')
  const [aiAnalysisTime, setAiAnalysisTime] = useState('')
  const [aiAnalysisId, setAiAnalysisId] = useState<number | null>(null)
  const [analysisTab, setAnalysisTab] = useState<'ai' | 'history'>('history')

  const aiMutation = useMutation({
    mutationFn: analyzeCryptoKlines,
    onSuccess: (res) => {
      setAiAnalysis(res.data?.analysis ?? '')
      setAiAnalysisTime(res.data?.createdAt ?? dayjs().format('YYYY-MM-DD HH:mm:ss'))
      setAiAnalysisId(res.data?.id ?? null)
      analysesQuery.refetch()
    },
    onError: () => {
      Toast.show({ content: 'AI 分析失败，请检查 AI 配置' })
    },
  })

  const handleAiAnalyze = () => {
    const kd = klineQuery.data
    if (!kd?.klines?.length || aiMutation.isPending) return
    setAiAnalysis('')
    setAiAnalysisTime('')
    setAiAnalysisId(null)
    aiMutation.mutate({
      symbol,
      baseCurrency,
      interval: klineInterval,
      klines: kd.klines,
      rsi6: kd.rsi6,
      rsi14: kd.rsi14,
      buyPrice: asset?.buyPrice,
    })
  }

  const destroyChart = () => {
    if (crosshairHandlerRef.current && chartApiRef.current) {
      chartApiRef.current.unsubscribeCrosshairMove(crosshairHandlerRef.current)
    }
    crosshairHandlerRef.current = null
    buyPriceLineRef.current = null
    chartApiRef.current?.remove()
    chartApiRef.current = null
    candleSeriesRef.current = null
    volumeSeriesRef.current = null
  }

  const tzOffset = -new Date().getTimezoneOffset() * 60

  const updateData = (kd: NonNullable<typeof klineQuery.data>) => {
    const { current: candleSeries } = candleSeriesRef
    const { current: volumeSeries } = volumeSeriesRef
    if (!candleSeries || !volumeSeries) return

    const candleData: CandlestickData[] = kd.klines.map((k) => ({
      time: (Math.floor(k.timestamp / 1000) + tzOffset) as CandlestickData['time'],
      open: k.open,
      high: k.high,
      low: k.low,
      close: k.close,
    }))
    const volumeData: HistogramData[] = kd.klines.map((k) => ({
      time: (Math.floor(k.timestamp / 1000) + tzOffset) as CandlestickData['time'],
      value: k.volume,
      color: k.close >= k.open ? 'rgba(5,150,105,0.3)' : 'rgba(220,38,38,0.3)',
    }))

    candleSeries.setData(candleData)
    volumeSeries.setData(volumeData)
  }

  const createChart = (kd: NonNullable<typeof klineQuery.data>) => {
    const chart = createLightweightChart(chartRef.current!, {
      autoSize: true,
      layout: {
        background: { color: 'transparent' },
        textColor: '#8aa29a',
      },
      grid: {
        vertLines: { color: 'rgba(18,44,52,0.06)' },
        horzLines: { color: 'rgba(18,44,52,0.06)' },
      },
      crosshair: {
        mode: 0,
      },
      rightPriceScale: {
        scaleMargins: { top: 0, bottom: 0.25 },
        borderVisible: false,
      },
      timeScale: {
        timeVisible: true,
        secondsVisible: false,
        borderVisible: false,
        barSpacing: 24,
        minBarSpacing: 8,
      },
      handleScroll: { vertTouchDrag: false },
    })

    const candleSeries = chart.addSeries(CandlestickSeries, {
      upColor: '#059669',
      downColor: '#dc2626',
      borderDownColor: '#dc2626',
      borderUpColor: '#059669',
      wickDownColor: '#dc2626',
      wickUpColor: '#059669',
      priceFormat: { type: 'custom', formatter: formatPrice },
    })

    const volumeSeries = chart.addSeries(HistogramSeries, {
      priceScaleId: 'volume',
      priceFormat: { type: 'volume' },
    })

    chart.priceScale('volume').applyOptions({
      scaleMargins: { top: 0.8, bottom: 0 },
    })

    if (asset?.buyPrice != null && asset.buyPrice > 0) {
      buyPriceLineRef.current = candleSeries.createPriceLine({
        price: asset.buyPrice,
        color: '#d17a22',
        lineWidth: 1,
        lineStyle: 2,
        axisLabelVisible: true,
        title: '买入',
      })
    }

    chartApiRef.current = chart
    candleSeriesRef.current = candleSeries
    volumeSeriesRef.current = volumeSeries

    const handler = (param: MouseEventParams) => {
      const el = tooltipRef.current
      if (!el) return
      if (!param.point || !param.time) {
        el.style.display = 'none'
        return
      }
      const cd = param.seriesData.get(candleSeries) as CandlestickData | undefined
      if (!cd) {
        el.style.display = 'none'
        return
      }
      const vd = param.seriesData.get(volumeSeries) as HistogramData | undefined
      const isUp = cd.close >= cd.open
      const c = isUp ? '#059669' : '#dc2626'
      el.style.display = 'block'
      el.innerHTML = `
        <div style="font-weight:600;color:${c}">
          <div>开 ${formatPrice(cd.open)}</div>
          <div>高 ${formatPrice(cd.high)}</div>
          <div>低 ${formatPrice(cd.low)}</div>
          <div>收 ${formatPrice(cd.close)}</div>
        </div>
        <div style="color:#6f817d;font-size:10px;margin-top:2px">量 ${(vd?.value ?? 0).toLocaleString()}</div>
      `
      const left = param.point.x + 12
      const top = param.point.y - 40
      el.style.left = left + 'px'
      el.style.top = top + 'px'
    }
    chart.subscribeCrosshairMove(handler)
    crosshairHandlerRef.current = handler

    updateData(kd)

    const klines = kd.klines
    const last = klines[klines.length - 1]
    const first = klines[0]
    const from = Math.floor(first.timestamp / 1000) + tzOffset
    const to = Math.floor(last.timestamp / 1000) + tzOffset
    const range = to - from
    const step = range / (klines.length - 1) || 60
    const visibleFrom = to - step * 59
    chart.timeScale().setVisibleRange({
      from: Math.max(from, visibleFrom) as CandlestickData['time'],
      to: to as CandlestickData['time'],
    })
  }

  useEffect(() => {
    if (view !== 'chart') {
      destroyChart()
      return
    }
    const kd = klineQuery.data
    if (!kd?.klines?.length || !chartRef.current) return

    if (chartApiRef.current) {
      updateData(kd)
      return
    }

    createChart(kd)
    return destroyChart
  })

  return (
    <div style={{ height: '100vh', display: 'flex', flexDirection: 'column', background: '#fff' }}>
      <NavBar onBack={goBack}>
        <span style={{ fontSize: 18, fontWeight: 800, color: '#17333b' }}>
          {symbol}/{baseCurrency}
          {(() => {
            const p = asset?.lastPrice
            return p != null ? (
              <span style={{ marginLeft: 10, fontSize: 16, fontWeight: 800, color: '#0f766e' }}>
                {formatPrice(p)}
              </span>
            ) : null
          })()}
          {renderPnlBadge(asset?.lastPrice, asset?.buyPrice)}
        </span>
      </NavBar>

      {view === 'chart' && rangeHighLow != null && (
        <div style={{ display: 'flex', padding: '2px 16px', gap: 12, fontSize: 12, color: '#6f817d', fontWeight: 500 }}>
          <span>高 {formatPrice(rangeHighLow.high)}</span>
          <span>低 {formatPrice(rangeHighLow.low)}</span>
        </div>
      )}

      <div style={{ padding: '0 16px', display: 'flex', alignItems: 'center', gap: 8 }}>
        <span style={{ flex: 1 }} />
        <span style={{ display: 'flex', gap: 4 }}>
          <span
            style={{ padding: '3px 10px', borderRadius: 999, fontSize: 11, fontWeight: 600, cursor: 'pointer',
              background: view === 'chart' ? '#122c34' : '#edf4ef', color: view === 'chart' ? '#fff' : '#355b52' }}
            onClick={() => setView('chart')}
          >图表</span>
          <span
            style={{ padding: '3px 10px', borderRadius: 999, fontSize: 11, fontWeight: 600, cursor: 'pointer',
              background: view === 'list' ? '#122c34' : '#edf4ef', color: view === 'list' ? '#fff' : '#355b52' }}
            onClick={() => setView('list')}
          >列表</span>
        </span>
      </div>

      {view === 'chart' && (
        <div style={{ display: 'flex', gap: 6, padding: '6px 16px', alignItems: 'center' }}>
          {['1m', '5m', '15m', '30m', '1h'].map((iv) => (
            <span key={iv} style={{ padding: '3px 10px', borderRadius: 999, fontSize: 11, fontWeight: 600, cursor: 'pointer',
              background: klineInterval === iv ? '#122c34' : '#edf4ef', color: klineInterval === iv ? '#fff' : '#355b52' }}
              onClick={() => setKlineInterval(iv)}>{iv}</span>
          ))}

        </div>
      )}

      <div style={{ flex: 1, overflow: 'hidden', padding: '0 8px 8px' }}>
        {view === 'chart' ? (() => {
          const kd = klineQuery.data
          if (klineQuery.isLoading) {
            return <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', fontSize: 13, color: '#8aa29a' }}>加载中…</div>
          }
          if (!kd || !kd.klines || kd.klines.length === 0) {
            return <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', fontSize: 13, color: '#8aa29a' }}>暂无K线数据</div>
          }
          return (
            <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
              {(kd.rsi6 != null || kd.rsi14 != null) && (
                <div style={{ display: 'flex', alignItems: 'center', gap: 12, padding: '4px 10px' }}>
                  {kd.rsi6 != null && (() => {
                    const r = kd.rsi6
                    const isHigh = r >= 70; const isLow = r <= 30
                    const c = isHigh ? '#dc2626' : isLow ? '#059669' : '#17333b'
                    const bg = isHigh ? 'rgba(220,38,38,0.1)' : isLow ? 'rgba(5,150,105,0.1)' : 'rgba(23,51,59,0.06)'
                    const label = isHigh ? '超买' : isLow ? '超卖' : '正常'
                    return <span style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                      <span style={{ fontSize: 11, color: '#8aa29a', fontWeight: 500 }}>RSI(6)</span>
                      <span style={{ fontSize: 15, fontWeight: 800, color: c }}>{r.toFixed(1)}</span>
                      <span style={{ fontSize: 9, padding: '1px 5px', borderRadius: 999, background: bg, color: c }}>{label}</span>
                    </span>
                  })()}
                  {kd.rsi14 != null && (() => {
                    const r = kd.rsi14
                    const isHigh = r >= 70; const isLow = r <= 30
                    const c = isHigh ? '#dc2626' : isLow ? '#059669' : '#17333b'
                    const bg = isHigh ? 'rgba(220,38,38,0.1)' : isLow ? 'rgba(5,150,105,0.1)' : 'rgba(23,51,59,0.06)'
                    const label = isHigh ? '超买' : isLow ? '超卖' : '正常'
                    return <span style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                      <span style={{ fontSize: 11, color: '#8aa29a', fontWeight: 500 }}>RSI(14)</span>
                      <span style={{ fontSize: 15, fontWeight: 800, color: c }}>{r.toFixed(1)}</span>
                      <span style={{ fontSize: 9, padding: '1px 5px', borderRadius: 999, background: bg, color: c }}>{label}</span>
                    </span>
                  })()}
                </div>
              )}
              <div style={{ flex: 1, minHeight: 0, position: 'relative' }}>
                <div ref={chartRef} style={{ width: '100%', height: '100%' }} />
                <div ref={tooltipRef} style={{
                  display: 'none', position: 'absolute', zIndex: 100, pointerEvents: 'none',
                  borderRadius: 12, background: '#fff', padding: '6px 10px', fontSize: 11,
                  boxShadow: '0 4px 12px rgba(0,0,0,0.1)', whiteSpace: 'nowrap',
                }} />
              </div>
              <div style={{ display: 'flex', gap: 8, padding: '0 4px 4px' }}>
                  <span style={{ padding: '3px 10px', borderRadius: 999, fontSize: 11, fontWeight: 600, cursor: 'pointer',
                    background: analysisTab === 'ai' ? '#122c34' : '#edf4ef', color: analysisTab === 'ai' ? '#fff' : '#355b52' }}
                    onClick={() => setAnalysisTab('ai')}>AI 分析</span>
                  <span style={{ padding: '3px 10px', borderRadius: 999, fontSize: 11, fontWeight: 600, cursor: 'pointer',
                    background: analysisTab === 'history' ? '#122c34' : '#edf4ef', color: analysisTab === 'history' ? '#fff' : '#355b52' }}
                    onClick={() => setAnalysisTab('history')}>历史分析</span>
                </div>
              {analysisTab === 'ai' && (
                <div style={{
                  padding: '10px 12px', fontSize: 13, lineHeight: 1.7, color: '#17333b',
                  background: '#edf4ef', borderRadius: 10, margin: '0 4px 4px',
                  maxHeight: 360, overflowY: 'auto',
                }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 4 }}>
                    <span style={{ fontSize: 10, color: '#8aa29a', fontWeight: 600 }}>AI 分析</span>
                    <span style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      {aiAnalysisTime && <span style={{ fontSize: 10, color: '#8aa29a' }}>{aiAnalysisTime}</span>}
                      <span
                        style={{ padding: '3px 12px', borderRadius: 999, fontSize: 11, fontWeight: 800, cursor: aiMutation.isPending ? 'not-allowed' : 'pointer',
                          background: '#059669', color: '#fff', opacity: aiMutation.isPending ? 0.6 : 1 }}
                        onClick={handleAiAnalyze}
                      >{aiMutation.isPending ? '分析中…' : 'AI 分析'}</span>
                    </span>
                  </div>
                  {aiAnalysis ? (
                    <ReactMarkdown remarkPlugins={[remarkGfm]}>{aiAnalysis}</ReactMarkdown>
                  ) : (
                    <div style={{ color: '#8aa29a', textAlign: 'center', padding: '20px 0' }}>
                      暂无分析，点击右上角「AI 分析」按钮开始
                    </div>
                  )}
                </div>
              )}
              {analysisTab === 'history' && analysesQuery.data && analysesQuery.data.length > 0 && (
                <div style={{
                  padding: '10px 12px', fontSize: 13, lineHeight: 1.7, color: '#17333b',
                  background: '#f6f8f5', borderRadius: 10, margin: '0 4px 4px',
                  maxHeight: 360, overflowY: 'auto',
                }}>
                  <div style={{ fontSize: 10, color: '#8aa29a', marginBottom: 6, fontWeight: 600 }}>历史分析</div>
                  {analysesQuery.data.filter(item => aiAnalysisId == null || item.id !== aiAnalysisId).map((item) => (
                    <div key={item.id} style={{ marginBottom: 10, paddingBottom: 10, borderBottom: '1px solid #e0ebe3' }}>
                      <div style={{ fontSize: 10, color: '#8aa29a', marginBottom: 2 }}>
                        {dayjs(item.createdAt).format('MM-DD HH:mm:ss')}
                      </div>
                      <ReactMarkdown remarkPlugins={[remarkGfm]}>{item.content}</ReactMarkdown>
                    </div>
                  ))}
                </div>
              )}
              {analysisTab === 'history' && analysesQuery.data && analysesQuery.data.length === 0 && (
                <div style={{
                  padding: '10px 12px', fontSize: 13, lineHeight: 1.7, color: '#8aa29a',
                  background: '#f6f8f5', borderRadius: 10, margin: '0 4px 4px',
                  maxHeight: 360, overflowY: 'auto',
                  textAlign: 'center',
                }}>
                  暂无历史分析记录
                </div>
              )}
            </div>
          )
        })() : (
          priceHistoryQuery.data && priceHistoryQuery.data.length > 0 ? (
            <div style={{ overflowY: 'auto', height: '100%', display: 'flex', flexDirection: 'column', gap: 3 }}>
              {priceHistoryQuery.data.slice().reverse().map((pt, i, arr) => {
                const prev = arr[i + 1]
                const dir = prev ? (pt.price > prev.price ? 'up' : pt.price < prev.price ? 'down' : 'flat') : 'flat'
                return (
                  <div key={i} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '6px 10px', borderRadius: 8, background: i % 2 === 0 ? '#f6f8f5' : 'transparent', fontSize: 12 }}>
                    <span style={{ color: '#8aa29a', minWidth: 90 }}>{dayjs(pt.timestamp / 1e6).format('MM-DD HH:mm')}</span>
                    <span style={{ fontWeight: 600, color: '#17333b' }}>{formatPrice(pt.price)}</span>
                    <span style={{
                      fontWeight: 600, minWidth: 36, textAlign: 'right',
                      color: dir === 'up' ? '#059669' : dir === 'down' ? '#dc2626' : '#8aa29a',
                    }}>{dir === 'up' ? '↑' : dir === 'down' ? '↓' : '—'}</span>
                  </div>
                )
              })}
            </div>
          ) : (
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', fontSize: 13, color: '#8aa29a' }}>
              {priceHistoryQuery.isLoading ? '加载中…' : '暂无数据'}
            </div>
          )
        )}
      </div>
    </div>
  )
}
