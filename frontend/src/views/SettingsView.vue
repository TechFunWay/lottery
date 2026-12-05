<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { footballConfigApi, aiVisionApi } from '../api'
import type { FootballConfigStatus, FootballTestResult, AIVisionConfigStatus } from '../types'
import { KeyRound, Save, TestTube2, Trash2, ExternalLink, CheckCircle2, XCircle, Info, RefreshCw, ScanLine } from 'lucide-vue-next'

const status = ref<FootballConfigStatus | null>(null)
const loading = ref(false)
const newKey = ref('')
const saving = ref(false)
const clearing = ref(false)
const testing = ref(false)
const lastTest = ref<FootballTestResult | null>(null)
const message = ref<{ type: 'success' | 'error' | 'info'; text: string } | null>(null)

// 清除 Key 的确认弹窗（替代原生 confirm）
const clearConfirm = ref(false)

const sourceLabel = computed(() => {
  if (!status.value) return ''
  switch (status.value.source) {
    case 'user': return '个人配置'
    case 'admin': return '管理员全局配置'
    case 'env': return '环境变量'
    case 'builtin': return '内置(随应用发布)'
    default: return '未配置'
  }
})

const sourceBadge = computed(() => {
  if (!status.value) return 'bg-slate-100 text-slate-600'
  switch (status.value.source) {
    case 'user': return 'bg-emerald-100 text-emerald-700 border-emerald-200'
    case 'admin': return 'bg-blue-100 text-blue-700 border-blue-200'
    case 'env': return 'bg-purple-100 text-purple-700 border-purple-200'
    case 'builtin': return 'bg-slate-100 text-slate-700 border-slate-200'
    default: return 'bg-amber-100 text-amber-700 border-amber-200'
  }
})

const showMessage = (type: 'success' | 'error' | 'info', text: string) => {
  message.value = { type, text }
  setTimeout(() => { message.value = null }, 3500)
}

const loadStatus = async () => {
  loading.value = true
  try {
    const res = await footballConfigApi.getMyStatus()
    status.value = res.data
  } catch (err: any) {
    showMessage('error', err.response?.data?.error || '加载状态失败')
  } finally {
    loading.value = false
  }
}

const handleSave = async () => {
  const key = newKey.value.trim()
  if (!key) {
    showMessage('error', '请输入 Key')
    return
  }
  saving.value = true
  try {
    const res = await footballConfigApi.setMyKey(key)
    showMessage('success', res.message)
    newKey.value = ''
    await loadStatus()
  } catch (err: any) {
    showMessage('error', err.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

const handleTest = async () => {
  testing.value = true
  lastTest.value = null
  try {
    const res = await footballConfigApi.testKey(newKey.value.trim())
    lastTest.value = res.data
  } catch (err: any) {
    lastTest.value = { success: false, message: err.response?.data?.error || '测试失败' }
  } finally {
    testing.value = false
  }
}

const handleClear = () => {
  clearConfirm.value = true
}

const doClear = async () => {
  clearConfirm.value = false
  clearing.value = true
  try {
    const res = await footballConfigApi.setMyKey('')
    showMessage('success', res.message)
    await loadStatus()
  } catch (err: any) {
    showMessage('error', err.response?.data?.error || '清除失败')
  } finally {
    clearing.value = false
  }
}

// ===== AI 拍照识别配置 =====
const aiStatus = ref<AIVisionConfigStatus | null>(null)
const aiLoading = ref(false)
const aiBaseUrl = ref('')
const aiModel = ref('')
const aiApiKey = ref('')
const aiSaving = ref(false)
const aiClearing = ref(false)
const aiTesting = ref(false)
const aiTestResult = ref<{ ok: boolean; text: string } | null>(null)
const aiClearConfirm = ref(false)

const aiSourceLabel = computed(() => {
  if (!aiStatus.value) return ''
  switch (aiStatus.value.source) {
    case 'user': return '个人配置'
    case 'admin': return '管理员全局配置'
    case 'env': return '环境变量'
    case 'builtin': return '内置(随应用发布)'
    default: return '未配置'
  }
})

const aiSourceBadge = computed(() => {
  if (!aiStatus.value) return 'bg-slate-100 text-slate-600'
  switch (aiStatus.value.source) {
    case 'user': return 'bg-emerald-100 text-emerald-700 border-emerald-200'
    case 'admin': return 'bg-blue-100 text-blue-700 border-blue-200'
    case 'env': return 'bg-purple-100 text-purple-700 border-purple-200'
    case 'builtin': return 'bg-slate-100 text-slate-700 border-slate-200'
    default: return 'bg-amber-100 text-amber-700 border-amber-200'
  }
})

const loadAIStatus = async () => {
  aiLoading.value = true
  try {
    const res = await aiVisionApi.getMyConfig()
    aiStatus.value = res.data
  } catch (err: any) {
    showMessage('error', err.response?.data?.error || 'AI 配置加载失败')
  } finally {
    aiLoading.value = false
  }
}

const aiHandleSave = async () => {
  if (!aiBaseUrl.value.trim() || !aiModel.value.trim() || !aiApiKey.value.trim()) {
    showMessage('error', '接口地址、模型名与 API Key 都必填')
    return
  }
  aiSaving.value = true
  try {
    const res = await aiVisionApi.setMyConfig({
      base_url: aiBaseUrl.value.trim(),
      model: aiModel.value.trim(),
      api_key: aiApiKey.value.trim()
    })
    showMessage('success', res.message)
    aiApiKey.value = ''
    await loadAIStatus()
  } catch (err: any) {
    showMessage('error', err.response?.data?.error || '保存失败')
  } finally {
    aiSaving.value = false
  }
}

const aiHandleTest = async () => {
  aiTesting.value = true
  aiTestResult.value = null
  try {
    const res = await aiVisionApi.testConfig({
      base_url: aiBaseUrl.value.trim() || undefined,
      model: aiModel.value.trim() || undefined,
      api_key: aiApiKey.value.trim() || undefined
    })
    aiTestResult.value = { ok: true, text: `连接成功（${res.data.model}，${res.data.elapsed_ms}ms）` }
  } catch (err: any) {
    aiTestResult.value = { ok: false, text: err.response?.data?.error || '测试失败' }
  } finally {
    aiTesting.value = false
  }
}

const aiDoClear = async () => {
  aiClearConfirm.value = false
  aiClearing.value = true
  try {
    const res = await aiVisionApi.setMyConfig({ base_url: '', api_key: '', model: '' })
    showMessage('success', res.message)
    aiBaseUrl.value = ''
    aiModel.value = ''
    aiApiKey.value = ''
    await loadAIStatus()
  } catch (err: any) {
    showMessage('error', err.response?.data?.error || '清除失败')
  } finally {
    aiClearing.value = false
  }
}

onMounted(loadStatus)
onMounted(loadAIStatus)
</script>

<template>
  <div class="max-w-3xl mx-auto p-4 sm:p-6">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-slate-800 flex items-center gap-2">
        <KeyRound class="w-6 h-6 text-blue-600" />
        数据源设置
      </h1>
      <p class="text-sm text-slate-500 mt-1">配置 API-Football Key 以启用「一键抓取开奖结果」自动验证中奖</p>
    </div>

    <!-- Toast 提示 -->
    <div
      v-if="message"
      class="mb-4 p-3 rounded-lg text-sm"
      :class="{
        'bg-emerald-50 border border-emerald-200 text-emerald-700': message.type === 'success',
        'bg-red-50 border border-red-200 text-red-700': message.type === 'error',
        'bg-blue-50 border border-blue-200 text-blue-700': message.type === 'info',
      }"
    >
      {{ message.text }}
    </div>

    <!-- 当前状态卡片 -->
    <div class="bg-white rounded-2xl card-shadow p-6 mb-6">
      <div class="flex items-center justify-between mb-4">
        <h2 class="text-lg font-semibold text-slate-800">当前状态</h2>
        <button
          @click="loadStatus"
          :disabled="loading"
          class="p-1.5 rounded-lg hover:bg-slate-100 text-slate-500 transition-colors disabled:opacity-50"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': loading }" />
        </button>
      </div>

      <div v-if="status" class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-sm text-slate-600">是否配置</span>
          <span v-if="status.configured" class="inline-flex items-center gap-1 text-sm font-medium text-emerald-600">
            <CheckCircle2 class="w-4 h-4" />
            已配置
          </span>
          <span v-else class="inline-flex items-center gap-1 text-sm font-medium text-amber-600">
            <XCircle class="w-4 h-4" />
            未配置
          </span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-slate-600">Key 来源</span>
          <span :class="['inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border', sourceBadge]">
            {{ sourceLabel }}
          </span>
        </div>
        <div v-if="status.masked_key" class="flex items-center justify-between">
          <span class="text-sm text-slate-600">当前 Key</span>
          <code class="text-xs text-slate-700 font-mono bg-slate-100 px-2 py-1 rounded">{{ status.masked_key }}</code>
        </div>
      </div>
      <div v-else class="text-sm text-slate-400">加载中...</div>
    </div>

    <!-- 配置 Key -->
    <div class="bg-white rounded-2xl card-shadow p-6 mb-6">
      <h2 class="text-lg font-semibold text-slate-800 mb-1">配置我的 Key</h2>
      <p class="text-xs text-slate-500 mb-4">留空则保存即清除;每人最多配置 1 个 Key,优先级最高</p>

      <label class="block text-sm font-medium text-slate-700 mb-1">API-Football Key</label>
      <input
        v-model="newKey"
        type="password"
        placeholder="例如: xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
        class="w-full px-4 py-2.5 border border-slate-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none transition-all font-mono text-sm"
        @keyup.enter="handleSave"
      />

      <!-- 测试结果 -->
      <div v-if="lastTest" class="mt-3 p-3 rounded-lg text-sm flex items-start gap-2"
        :class="lastTest.success ? 'bg-emerald-50 border border-emerald-200 text-emerald-700' : 'bg-red-50 border border-red-200 text-red-700'">
        <CheckCircle2 v-if="lastTest.success" class="w-4 h-4 flex-shrink-0 mt-0.5" />
        <XCircle v-else class="w-4 h-4 flex-shrink-0 mt-0.5" />
        <span>{{ lastTest.message }}</span>
      </div>

      <div class="flex flex-wrap items-center gap-2 mt-4">
        <button
          @click="handleSave"
          :disabled="saving || !newKey.trim()"
          class="inline-flex items-center gap-1.5 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-sm font-medium transition-colors disabled:opacity-50"
        >
          <RefreshCw v-if="saving" class="w-4 h-4 animate-spin" />
          <Save v-else class="w-4 h-4" />
          保存
        </button>
        <button
          @click="handleTest"
          :disabled="testing"
          class="inline-flex items-center gap-1.5 px-4 py-2 bg-amber-50 hover:bg-amber-100 text-amber-700 border border-amber-200 rounded-lg text-sm font-medium transition-colors disabled:opacity-50"
        >
          <RefreshCw v-if="testing" class="w-4 h-4 animate-spin" />
          <TestTube2 v-else class="w-4 h-4" />
          {{ newKey.trim() ? '测试输入的 Key' : '测试当前 Key' }}
        </button>
        <button
          v-if="status?.source === 'user'"
          @click="handleClear"
          :disabled="clearing"
          class="inline-flex items-center gap-1.5 px-4 py-2 bg-red-50 hover:bg-red-100 text-red-700 border border-red-200 rounded-lg text-sm font-medium transition-colors disabled:opacity-50"
        >
          <RefreshCw v-if="clearing" class="w-4 h-4 animate-spin" />
          <Trash2 v-else class="w-4 h-4" />
          清除我的 Key
        </button>
      </div>
    </div>

    <!-- 注册说明 -->
    <div class="bg-blue-50 border border-blue-200 rounded-2xl p-5 flex items-start gap-3 mb-8">
      <Info class="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5" />
      <div class="text-sm text-blue-900">
        <p class="font-medium mb-1">如何获取 API-Football Key?</p>
        <ol class="list-decimal pl-5 space-y-1 text-blue-800">
          <li>访问 <a href="https://dashboard.api-football.com/prod/register" target="_blank" rel="noopener" class="inline-flex items-center gap-0.5 underline font-medium">api-football.com 注册 <ExternalLink class="w-3 h-3" /></a>(邮箱注册,无需信用卡)</li>
          <li>登录后在 Dashboard 复制 API Key</li>
          <li>粘贴到上方输入框,点击「测试」验证,「保存」即可</li>
        </ol>
        <p class="text-xs text-blue-700 mt-2">免费版: <b>100 次/天</b> · 10 次/分,够个人日常使用。多人共享时建议每人配自己的 Key 以避免限流。</p>
      </div>
    </div>

    <!-- ===== AI 拍照识别 ===== -->
    <div class="flex items-center gap-2 mb-4">
      <ScanLine class="w-5 h-5 text-violet-600" />
      <h2 class="text-lg font-bold text-slate-800">AI 拍照识别</h2>
    </div>
    <p class="text-sm text-slate-500 mb-4 -mt-2">配置 OpenAI 兼容的视觉模型接口后，可在「购买记录 → 拍照识别」里拍照导入实体彩票号码。测试连通性会发送一张测试图片，验证模型确实支持图片输入。</p>

    <div class="bg-white rounded-2xl card-shadow p-6 mb-6">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-base font-semibold text-slate-800">当前状态</h3>
        <button
          @click="loadAIStatus"
          :disabled="aiLoading"
          class="p-1.5 rounded-lg hover:bg-slate-100 text-slate-500 transition-colors disabled:opacity-50"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': aiLoading }" />
        </button>
      </div>

      <div v-if="aiStatus" class="space-y-3">
        <div class="flex items-center justify-between">
          <span class="text-sm text-slate-600">是否可用</span>
          <span v-if="aiStatus.configured" class="inline-flex items-center gap-1 text-sm font-medium text-emerald-600">
            <CheckCircle2 class="w-4 h-4" />
            已配置
          </span>
          <span v-else class="inline-flex items-center gap-1 text-sm font-medium text-amber-600">
            <XCircle class="w-4 h-4" />
            未配置
          </span>
        </div>
        <div class="flex items-center justify-between">
          <span class="text-sm text-slate-600">配置来源</span>
          <span :class="['inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border', aiSourceBadge]">
            {{ aiSourceLabel }}
          </span>
        </div>
        <div v-if="aiStatus.base_url" class="flex items-center justify-between">
          <span class="text-sm text-slate-600">接口地址</span>
          <code class="text-xs text-slate-700 font-mono bg-slate-100 px-2 py-1 rounded max-w-[60%] truncate">{{ aiStatus.base_url }}</code>
        </div>
        <div v-if="aiStatus.model" class="flex items-center justify-between">
          <span class="text-sm text-slate-600">识别模型</span>
          <code class="text-xs text-slate-700 font-mono bg-slate-100 px-2 py-1 rounded">{{ aiStatus.model }}</code>
        </div>
        <div v-if="aiStatus.masked_key" class="flex items-center justify-between">
          <span class="text-sm text-slate-600">API Key</span>
          <code class="text-xs text-slate-700 font-mono bg-slate-100 px-2 py-1 rounded">{{ aiStatus.masked_key }}</code>
        </div>
      </div>
      <div v-else class="text-sm text-slate-400">加载中...</div>
    </div>

    <div class="bg-white rounded-2xl card-shadow p-6 mb-6">
      <h3 class="text-base font-semibold text-slate-800 mb-1">配置我的 AI 接口</h3>
      <p class="text-xs text-slate-500 mb-4">个人配置优先级最高；API Key 留空保存即清除个人配置</p>

      <div class="space-y-3">
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">接口地址（base_url）</label>
          <input
            v-model="aiBaseUrl"
            :placeholder="aiStatus?.user_configured ? '' : '例如: https://open.bigmodel.cn/api/paas/v4'"
            class="w-full px-4 py-2.5 border border-slate-300 rounded-lg focus:ring-2 focus:ring-violet-500 focus:border-transparent outline-none transition-all font-mono text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">模型名（支持图片输入的视觉模型）</label>
          <input
            v-model="aiModel"
            placeholder="例如: glm-4v-flash / qwen-vl-plus / gpt-4o-mini"
            class="w-full px-4 py-2.5 border border-slate-300 rounded-lg focus:ring-2 focus:ring-violet-500 focus:border-transparent outline-none transition-all font-mono text-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-slate-700 mb-1">API Key</label>
          <input
            v-model="aiApiKey"
            type="password"
            :placeholder="aiStatus?.user_configured ? '已保存（留空保存则清除）' : '在模型服务商控制台获取'"
            class="w-full px-4 py-2.5 border border-slate-300 rounded-lg focus:ring-2 focus:ring-violet-500 focus:border-transparent outline-none transition-all font-mono text-sm"
          />
        </div>
      </div>

      <!-- 测试结果 -->
      <div v-if="aiTestResult" class="mt-3 p-3 rounded-lg text-sm flex items-start gap-2"
        :class="aiTestResult.ok ? 'bg-emerald-50 border border-emerald-200 text-emerald-700' : 'bg-red-50 border border-red-200 text-red-700'">
        <CheckCircle2 v-if="aiTestResult.ok" class="w-4 h-4 flex-shrink-0 mt-0.5" />
        <XCircle v-else class="w-4 h-4 flex-shrink-0 mt-0.5" />
        <span class="break-all">{{ aiTestResult.text }}</span>
      </div>

      <div class="flex flex-wrap items-center gap-2 mt-4">
        <button
          @click="aiHandleSave"
          :disabled="aiSaving || !aiBaseUrl.trim() || !aiModel.trim() || !aiApiKey.trim()"
          class="inline-flex items-center gap-1.5 px-4 py-2 bg-violet-600 hover:bg-violet-700 text-white rounded-lg text-sm font-medium transition-colors disabled:opacity-50"
        >
          <RefreshCw v-if="aiSaving" class="w-4 h-4 animate-spin" />
          <Save v-else class="w-4 h-4" />
          保存
        </button>
        <button
          @click="aiHandleTest"
          :disabled="aiTesting"
          class="inline-flex items-center gap-1.5 px-4 py-2 bg-amber-50 hover:bg-amber-100 text-amber-700 border border-amber-200 rounded-lg text-sm font-medium transition-colors disabled:opacity-50"
        >
          <RefreshCw v-if="aiTesting" class="w-4 h-4 animate-spin" />
          <TestTube2 v-else class="w-4 h-4" />
          测试连通性
        </button>
        <button
          v-if="aiStatus?.user_configured"
          @click="aiClearConfirm = true"
          :disabled="aiClearing"
          class="inline-flex items-center gap-1.5 px-4 py-2 bg-red-50 hover:bg-red-100 text-red-700 border border-red-200 rounded-lg text-sm font-medium transition-colors disabled:opacity-50"
        >
          <RefreshCw v-if="aiClearing" class="w-4 h-4 animate-spin" />
          <Trash2 v-else class="w-4 h-4" />
          清除我的配置
        </button>
      </div>
    </div>

    <div class="bg-violet-50 border border-violet-200 rounded-2xl p-5 flex items-start gap-3">
      <Info class="w-5 h-5 text-violet-600 flex-shrink-0 mt-0.5" />
      <div class="text-sm text-violet-900">
        <p class="font-medium mb-1">用什么模型?</p>
        <ul class="list-disc pl-5 space-y-1 text-violet-800">
          <li>任何 OpenAI 兼容的<b>视觉（多模态）模型</b>都可以，接口地址填到版本段即可（如 <code class="font-mono text-xs">.../v1</code>、<code class="font-mono text-xs">.../v4</code>）</li>
          <li>智谱 <code class="font-mono text-xs">glm-4v-flash</code>（免费）、阿里 <code class="font-mono text-xs">qwen-vl-plus</code>、OpenAI <code class="font-mono text-xs">gpt-4o-mini</code> 等都可用</li>
          <li>识别结果先预览可修改，确认后才写入购买记录；号码看不清时请以人工核对为准</li>
          <li>彩票场景可能受模型服务商条款限制，商用或共享 Key 前请先确认服务商允许合法彩票票据识别</li>
          <li>默认禁止接口地址访问内网或本机；自建本地模型需在服务端设置 <code class="font-mono text-xs">AI_VISION_ALLOW_PRIVATE=1</code></li>
        </ul>
      </div>
    </div>
  </div>

  <!-- 清除 Key 确认弹窗（替代原生 confirm） -->
  <div v-if="clearConfirm" class="fixed inset-0 z-[60] flex items-center justify-center p-4">
    <div class="absolute inset-0 bg-black/40 backdrop-blur-sm" @click="clearConfirm = false"></div>
    <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-sm animate-slide-up">
      <div class="p-6 text-center">
        <div class="w-12 h-12 bg-amber-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <svg class="w-6 h-6 text-amber-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01M12 2a10 10 0 100 20 10 10 0 000-20z"/>
          </svg>
        </div>
        <h3 class="text-lg font-semibold text-slate-800 mb-2">清除自配 Key</h3>
        <p class="text-slate-600 text-sm">确定要清除你自配的 Key 吗？清除后将降级使用管理员/环境变量配置。</p>
      </div>
      <div class="border-t border-slate-100 px-6 py-4 flex gap-3">
        <button
          @click="clearConfirm = false"
          class="flex-1 px-4 py-2 text-slate-600 hover:bg-slate-100 rounded-xl font-medium transition-colors cursor-pointer"
        >
          取消
        </button>
        <button
          @click="doClear"
          class="flex-1 px-4 py-2 bg-amber-500 hover:bg-amber-600 text-white rounded-xl font-medium transition-colors cursor-pointer"
        >
          确认清除
        </button>
      </div>
    </div>
  </div>

  <!-- 清除 AI 配置确认弹窗 -->
  <div v-if="aiClearConfirm" class="fixed inset-0 z-[60] flex items-center justify-center p-4">
    <div class="absolute inset-0 bg-black/40 backdrop-blur-sm" @click="aiClearConfirm = false"></div>
    <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-sm animate-slide-up">
      <div class="p-6 text-center">
        <div class="w-12 h-12 bg-amber-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <ScanLine class="w-6 h-6 text-amber-500" />
        </div>
        <h3 class="text-lg font-semibold text-slate-800 mb-2">清除 AI 拍照识别配置</h3>
        <p class="text-slate-600 text-sm">确定要清除你自配的 AI 接口吗？清除后将降级使用管理员/环境变量配置。</p>
      </div>
      <div class="border-t border-slate-100 px-6 py-4 flex gap-3">
        <button
          @click="aiClearConfirm = false"
          class="flex-1 px-4 py-2 text-slate-600 hover:bg-slate-100 rounded-xl font-medium transition-colors cursor-pointer"
        >
          取消
        </button>
        <button
          @click="aiDoClear"
          class="flex-1 px-4 py-2 bg-amber-500 hover:bg-amber-600 text-white rounded-xl font-medium transition-colors cursor-pointer"
        >
          确认清除
        </button>
      </div>
    </div>
  </div>
</template>
