/**
 * 自适应格式化币价
 *
 * 策略：根据价格量级自适应小数位，同时去掉尾部的零
 * - ≥ 1000 (BTC)： 显示 2 位小数，如 105,234.50 → 105,234.5
 * - ≥ 1 (ETH)：    显示 4 位小数，如 1,234.5678 → 1,234.5678
 * - ≥ 0.01 (DOGE)：显示 6 位小数
 * - ≥ 0.0001 (SHIB)：显示 8 位小数
 * - ≥ 0.000001：   显示 10 位小数
 * - 更小：          显示 12 位小数
 *
 * 最小显示 2 位小数（防止 BTC 这样的整数被四舍五入）
 * 尾数为零不显示
 */
export function formatPrice(value?: number): string {
  if (typeof value !== 'number' || Number.isNaN(value)) return ''
  const abs = Math.abs(value)
  if (abs === 0) return '0'

  let decimals: number
  if (abs >= 1000)        decimals = 2
  else if (abs >= 1)      decimals = 4
  else if (abs >= 0.01)   decimals = 6
  else if (abs >= 0.0001) decimals = 8
  else if (abs >= 0.000001) decimals = 10
  else                    decimals = 12

  const formatted = value.toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: decimals,
  })

  // 去掉尾部多余的零，如 "105,234.50" → "105,234.5"
  return formatted
    .replace(/(\.\d*?[1-9])0+(?=$|[^\d])/, '$1')
    .replace(/\.0+$/, '')
}

const PNL_UP = '#059669'
const PNL_DOWN = '#dc2626'

export function renderPnlBadge(lastPrice?: number, buyPrice?: number) {
  if (buyPrice == null || buyPrice <= 0 || lastPrice == null) return null
  const raw = (lastPrice - buyPrice) / buyPrice * 100
  const color = raw >= 0 ? PNL_UP : PNL_DOWN
  return (
    <span style={{ marginLeft: 6, fontSize: 13, fontWeight: 700, color }}>
      {raw >= 0 ? '+' : ''}{raw.toFixed(2)}%
    </span>
  )
}
