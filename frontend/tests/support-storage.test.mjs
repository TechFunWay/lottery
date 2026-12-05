import assert from 'node:assert/strict'
import { beforeEach, describe, it } from 'node:test'
import {
  getSupportState,
  markBannerDismissed,
  markSupported,
  markVersionPrompted,
  shouldAutoPrompt,
  shouldShowBanner,
} from '../src/utils/support.ts'

class MemoryStorage {
  constructor() { this.data = new Map() }
  getItem(key) { return this.data.get(key) ?? null }
  setItem(key, value) { this.data.set(key, value) }
  removeItem(key) { this.data.delete(key) }
}

describe('lottery 支持状态存储', () => {
  let storage
  beforeEach(() => {
    storage = new MemoryStorage()
    globalThis.localStorage = storage
  })

  it('新用户按版本自动提示，同版本只提示一次', () => {
    const state = getSupportState()
    assert.equal(shouldAutoPrompt(state, 'v1'), true)
    markVersionPrompted('v1')
    const next = getSupportState()
    assert.equal(storage.getItem('lottery.donate_auto_prompt_version'), 'v1')
    assert.equal(storage.getItem('donate_auto_prompt_version'), null)
    assert.equal(shouldAutoPrompt(next, 'v1'), false)
    assert.equal(shouldAutoPrompt(next, 'v2'), true)
  })

  it('暂不支持或关闭只抑制当前版本，重启后仍记住当前版本', () => {
    markVersionPrompted('v1')
    const state = getSupportState()
    assert.equal(shouldAutoPrompt(state, 'v1'), false)
    assert.equal(shouldAutoPrompt(state, 'v2'), true)
    assert.equal(state.supportedForever, false)
  })

  it('已支持意图永久停止自动提示', () => {
    markSupported('v1')
    const state = getSupportState()
    assert.equal(storage.getItem('lottery.donate_supported'), '1')
    assert.equal(storage.getItem('lottery.donate_supported_version'), 'v1')
    assert.equal(state.supportedForever, true)
    assert.equal(shouldAutoPrompt(state, 'v1'), false)
    assert.equal(shouldAutoPrompt(state, 'v2'), false)
  })

  it('迁移本应用旧前缀支持版本，并清理含糊 seen 键', () => {
    storage.setItem('lottery.donate_supported_version', 'v1')
    storage.setItem('lottery.donate_prompt_seen', '1')
    const state = getSupportState()
    assert.equal(state.supportedVersion, 'v1')
    assert.equal(state.supportedForever, true)
    assert.equal(storage.getItem('lottery.donate_supported'), '1')
    assert.equal(storage.getItem('lottery.donate_prompt_seen'), null)
  })

  it('明确旧永久标记仍视为已支持', () => {
    storage.setItem('lottery.donate_supported_forever', '1')
    const state = getSupportState()
    assert.equal(state.supportedForever, true)
    assert.equal(shouldAutoPrompt(state, 'v1'), false)
  })

  it('裸支持键不信任、不删除', () => {
    storage.setItem('donate_supported_version', 'other-app')
    storage.setItem('donate_dismissed_version', 'other-app-v1')
    storage.setItem('donate_dismissed_start', 'other-app-start')
    const state = getSupportState()
    assert.equal(state.supportedVersion, '')
    assert.equal(state.supportedForever, false)
    assert.equal(state.autoPromptVersion, '')
    assert.equal(shouldAutoPrompt(state, 'v1'), true)
    assert.equal(storage.getItem('donate_supported_version'), 'other-app')
    assert.equal(storage.getItem('donate_dismissed_version'), 'other-app-v1')
    assert.equal(storage.getItem('donate_dismissed_start'), 'other-app-start')
  })

  it('含糊旧前缀键在无支持记录时清理，且不永久屏蔽', () => {
    storage.setItem('lottery.donate_prompt_seen', '1')
    storage.setItem('lottery.donate_support_seen', '1')
    storage.setItem('lottery.donate_prompt_dismissed', '1')
    const state = getSupportState()
    assert.equal(state.supportedForever, false)
    assert.equal(storage.getItem('lottery.donate_prompt_seen'), null)
    assert.equal(storage.getItem('lottery.donate_support_seen'), null)
    assert.equal(storage.getItem('lottery.donate_prompt_dismissed'), null)
    assert.equal(shouldAutoPrompt(state, 'v1'), true)
  })

  it('旧 dismissed_version 只迁移为当前版本提示标记', () => {
    storage.setItem('lottery.donate_dismissed_version', 'v1')
    storage.setItem('lottery.donate_dismissed_start', 'old-start')
    const state = getSupportState()
    assert.equal(state.supportedForever, false)
    assert.equal(state.autoPromptVersion, 'v1')
    assert.equal(shouldAutoPrompt(state, 'v1'), false)
    assert.equal(shouldAutoPrompt(state, 'v2'), true)
    assert.equal(storage.getItem('lottery.donate_dismissed_version'), null)
    assert.equal(storage.getItem('lottery.donate_dismissed_start'), null)
  })

  it('横幅关闭状态按应用前缀和版本保存', () => {
    markBannerDismissed('v1')
    const state = getSupportState()
    assert.equal(storage.getItem('lottery.donate_banner_dismissed_version'), 'v1')
    assert.equal(storage.getItem('donate_banner_dismissed_version'), null)
    assert.equal(shouldShowBanner(state, 'v1'), false)
    assert.equal(shouldShowBanner(state, 'v2'), true)
  })

  it('历史支持记录不会挡住升级后的横幅', () => {
    storage.setItem('lottery.donate_supported_version', 'v1')
    const state = getSupportState()
    assert.equal(shouldShowBanner(state, 'v1'), false)
    assert.equal(shouldShowBanner(state, 'v2'), true)
    markBannerDismissed('v2')
    assert.equal(shouldShowBanner(getSupportState(), 'v2'), false)
  })

  it('版本号为空时不自动提示也不展示横幅', () => {
    const state = getSupportState()
    assert.equal(shouldAutoPrompt(state, ''), false)
    assert.equal(shouldShowBanner(state, ''), false)
  })
})
