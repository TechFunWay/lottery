// 支持作者提示：只有“已支持”永久抑制；暂不支持/关闭只抑制当前版本。
// 所有状态键都带 lottery. 前缀；裸键可能属于同源的其他应用，绝不读取或删除。
const KEY_SUPPORTED = 'lottery.donate_supported'
const KEY_SUPPORTED_VERSION = 'lottery.donate_supported_version'
const KEY_AUTO_PROMPT_VERSION = 'lottery.donate_auto_prompt_version'
const KEY_BANNER_DISMISSED_VERSION = 'lottery.donate_banner_dismissed_version'

const LEGACY_APP_KEYS = {
  supported: 'lottery.donate_supported_legacy',
  supportedForever: 'lottery.donate_supported_forever',
  promptSeen: 'lottery.donate_prompt_seen',
  supportSeen: 'lottery.donate_support_seen',
  promptDismissed: 'lottery.donate_prompt_dismissed',
  dismissedVersion: 'lottery.donate_dismissed_version',
  dismissedStart: 'lottery.donate_dismissed_start',
  bannerSeenVersion: 'lottery.donate_banner_seen_version',
  bannerDismissed: 'lottery.donate_banner_dismissed',
}

export interface SupportState {
  supportedVersion: string
  supportedForever: boolean
  autoPromptVersion: string
  bannerDismissedVersion: string
}

function read(key: string): string {
  try {
    return localStorage.getItem(key) || ''
  } catch {
    return ''
  }
}

function write(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    /* 隐私模式下不可用，忽略 */
  }
}

function remove(key: string) {
  try {
    localStorage.removeItem(key)
  } catch {
    /* 隐私模式下不可用，忽略 */
  }
}

export function getSupportState(): SupportState {
  const supportedVersion = read(KEY_SUPPORTED_VERSION)
  const supportedForever = read(KEY_SUPPORTED) === '1'
    || read(LEGACY_APP_KEYS.supported) === '1'
    || read(LEGACY_APP_KEYS.supportedForever) === '1'
    || !!supportedVersion

  if (supportedForever) write(KEY_SUPPORTED, '1')

  const autoPromptVersion = read(KEY_AUTO_PROMPT_VERSION) || read(LEGACY_APP_KEYS.dismissedVersion)
  if (autoPromptVersion) write(KEY_AUTO_PROMPT_VERSION, autoPromptVersion)

  const bannerDismissedVersion = read(KEY_BANNER_DISMISSED_VERSION)
    || read(LEGACY_APP_KEYS.bannerSeenVersion)
    || read(LEGACY_APP_KEYS.bannerDismissed)
  if (bannerDismissedVersion) write(KEY_BANNER_DISMISSED_VERSION, bannerDismissedVersion)

  // 只清理可证明属于 lottery 的旧前缀键；裸 donate_* 等键保持原样。
  Object.values(LEGACY_APP_KEYS).forEach(remove)

  return { supportedVersion, supportedForever, autoPromptVersion, bannerDismissedVersion }
}

export function markSupported(version: string) {
  write(KEY_SUPPORTED, '1')
  if (version) write(KEY_SUPPORTED_VERSION, version)
}

export function markVersionPrompted(version: string) {
  if (version) write(KEY_AUTO_PROMPT_VERSION, version)
}

export function markBannerDismissed(version: string) {
  if (version) write(KEY_BANNER_DISMISSED_VERSION, version)
}

export function shouldAutoPrompt(state: SupportState, version: string): boolean {
  return !!version && !state.supportedForever && state.autoPromptVersion !== version
}

export function shouldShowBanner(state: SupportState, version: string): boolean {
  return !!version && state.supportedVersion !== version && state.bannerDismissedVersion !== version
}
