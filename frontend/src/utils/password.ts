// 安全密码生成与校验（与后端策略一致：≥64 字符，≤72 字节）。

export const PASSWORD_MIN_CHARS = 64

const CHARSET =
  'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789' + '!@#$%^&*()-_=+[]{}<>?~'

// generateSecurePassword 用 Web Crypto 生成 64 位随机密码（拒绝采样避免取模偏差）。
export function generateSecurePassword(length = PASSWORD_MIN_CHARS): string {
  const out: string[] = []
  const max = Math.floor(256 / CHARSET.length) * CHARSET.length
  while (out.length < length) {
    const buf = new Uint8Array(length * 2)
    crypto.getRandomValues(buf)
    for (const b of buf) {
      if (b < max && out.length < length) {
        out.push(CHARSET[b % CHARSET.length])
      }
    }
  }
  return out.join('')
}

// validatePasswordClient 返回错误信息，空串表示通过（镜像后端 validatePassword）。
export function validatePasswordClient(pw: string): string {
  if ([...pw].length < PASSWORD_MIN_CHARS) {
    return `密码长度不能少于 ${PASSWORD_MIN_CHARS} 个字符，可点击「生成安全密码」自动生成`
  }
  if (new TextEncoder().encode(pw).length > 72) {
    return '密码超过 72 字节上限，请使用字母数字符号组合'
  }
  return ''
}
