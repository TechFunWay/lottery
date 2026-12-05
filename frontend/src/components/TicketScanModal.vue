<script setup lang="ts">
import { ref, computed } from 'vue'
import { aiVisionApi } from '../api'
import type { LotteryType, TicketRecognitionResult, TicketLineResult } from '../types'
import { LOTTERY_CONFIGS } from '../types'
import { parseNumberLines } from '../utils/numberParse'
import { prepareTicketImage, type PreparedTicketImage } from '../utils/ticketImage'
import { Camera, Image as ImageIcon, X, Loader2, ScanLine, AlertCircle, CheckCircle, Settings, RefreshCw } from 'lucide-vue-next'

const emit = defineEmits<{
  close: []
  /** 识别完成，把预填内容交给批量录入弹窗核对导入 */
  prefill: [payload: {
    type: LotteryType
    issue: string
    date: string
    multiple: number
    append: boolean
    text: string
  }]
  /** 未配置 AI，跳设置页 */
  goSettings: []
}>()

const lotteryTypes = LOTTERY_CONFIGS.map(c => c.type)

const loadingStatus = ref(true)
const configured = ref(false)
const configModel = ref('')
const checking = ref(false)

const previewUrl = ref('')
const prepared = ref<PreparedTicketImage | null>(null)
const preparing = ref(false)
const scanning = ref(false)
const scanError = ref('')
const result = ref<TicketRecognitionResult | null>(null)
const confirmed = ref(false)

// 可编辑的识别结果（彩种/期号/日期/号码行）
const game = ref<LotteryType>('大乐透')
const issue = ref('')
const purchaseDate = ref(new Date().toISOString().split('T')[0])
const multiple = ref(1)
const append = ref(false)
const text = ref('')
const fileInput = ref<HTMLInputElement | null>(null)
const cameraInput = ref<HTMLInputElement | null>(null)

const lineResult = computed(() => parseNumberLines(game.value, text.value))
const okLines = computed(() => lineResult.value.lines.filter((l): l is typeof l & { numbers: string } => !!l.numbers))
const failLines = computed(() => lineResult.value.lines.filter(l => !!l.error))

const canContinue = computed(() =>
  !!issue.value.trim() &&
  okLines.value.length > 0 &&
  failLines.value.length === 0 &&
  (!requiresConfirmation.value || confirmed.value)
)

const requiresConfirmation = computed(() =>
  !!result.value?.needs_review ||
  (result.value?.warnings.length || 0) > 0 ||
  (result.value?.lines.some(l => l.needs_review) || false)
)

const open = async () => {
  loadingStatus.value = true
  try {
    const res = await aiVisionApi.getMyConfig()
    configured.value = !!res.data?.configured
    configModel.value = res.data?.model || ''
  } catch {
    configured.value = false
  } finally {
    loadingStatus.value = false
  }
}
open()

const pick = (mode: 'camera' | 'gallery') => {
  scanError.value = ''
  if (mode === 'camera') cameraInput.value?.click()
  else fileInput.value?.click()
}

const onFileChange = async (e: Event) => {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  scanError.value = ''
  result.value = null
  prepared.value = null
  confirmed.value = false
  preparing.value = true
  try {
    const next = await prepareTicketImage(file)
    if (next.quality.blocked) {
      scanError.value = next.quality.warnings.join('；') || '图片质量过低，请重新拍摄'
      return
    }
    prepared.value = next
    previewUrl.value = next.dataUrl
  } catch (err: any) {
    scanError.value = err?.message || '图片读取失败，请重试'
  } finally {
    preparing.value = false
  }
}

const doRecognize = async (base64: string, mime: string) => {
  scanning.value = true
  scanError.value = ''
  try {
    const res = await aiVisionApi.recognizeTicket(base64, mime)
    applyResult(res.data)
  } catch (e: any) {
    scanError.value = e?.response?.data?.error || e?.message || '识别失败，请重试'
  } finally {
    scanning.value = false
  }
}

const startRecognize = () => {
  if (!prepared.value || scanning.value) return
  void doRecognize(prepared.value.base64, prepared.value.mime)
}

const applyResult = (data: TicketRecognitionResult) => {
  result.value = data
  if (data.game_matched && (lotteryTypes as string[]).includes(data.game)) {
    game.value = data.game as LotteryType
  }
  issue.value = data.issue || ''
  purchaseDate.value = data.purchase_date || new Date().toISOString().split('T')[0]
  multiple.value = data.multiplier && data.multiplier > 0 ? Math.min(data.multiplier, 99) : 1
  append.value = !!data.append
  text.value = (data.lines || []).map(l => l.text).join('\n')
  confirmed.value = false
}

const reset = () => {
  previewUrl.value = ''
  prepared.value = null
  result.value = null
  scanError.value = ''
  text.value = ''
  issue.value = ''
  multiple.value = 1
  append.value = false
  confirmed.value = false
}

const goImport = () => {
  emit('prefill', {
    type: game.value,
    issue: issue.value.trim(),
    date: purchaseDate.value,
    multiple: multiple.value,
    append: append.value,
    text: text.value
  })
}

const close = () => emit('close')
</script>

<template>
  <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
    <div class="absolute inset-0 bg-black/40 backdrop-blur-sm" @click="close"></div>
    <div class="relative bg-white rounded-2xl shadow-2xl w-full max-w-2xl max-h-[92vh] flex flex-col animate-slide-up">
      <!-- 头部 -->
      <div class="sticky top-0 bg-white border-b border-slate-100 px-5 sm:px-6 py-3.5 flex items-center justify-between rounded-t-2xl shrink-0">
        <h2 class="text-base sm:text-lg font-semibold text-slate-800 flex items-center gap-2">
          <span class="inline-flex items-center justify-center w-8 h-8 rounded-xl bg-violet-50">
            <ScanLine class="w-4.5 h-4.5 text-violet-500" />
          </span>
          拍照识别
        </h2>
        <button @click="close" class="p-1.5 text-slate-400 hover:text-slate-600 cursor-pointer min-h-10 min-w-10 flex items-center justify-center">
          <X class="w-5 h-5" />
        </button>
      </div>

      <div class="p-4 sm:p-6 space-y-4 overflow-y-auto">
        <!-- 未配置 AI -->
        <div v-if="!loadingStatus && !configured" class="text-center py-6 space-y-3">
          <Settings class="w-10 h-10 text-slate-300 mx-auto" />
          <p class="text-sm text-slate-500 leading-relaxed">
            还没有配置 AI 识别接口<br/>
            到「设置 → AI 拍照识别」填写接口地址、API Key 与模型名即可使用
          </p>
          <button
            @click="emit('goSettings')"
            class="px-4 py-2.5 bg-violet-500 hover:bg-violet-600 text-white text-sm rounded-xl font-medium transition-colors cursor-pointer"
          >去设置</button>
        </div>

        <template v-else>
          <!-- 选择图片 -->
          <div v-if="!prepared && !preparing" class="space-y-3">
            <div class="rounded-xl border-2 border-dashed border-slate-200 p-4 sm:p-6 text-center">
              <Camera class="w-8 h-8 text-slate-300 mx-auto mb-2" />
              <p class="text-sm text-slate-500 mb-3">给实体票拍一张清晰的照片</p>
              <div class="flex flex-col sm:flex-row items-center justify-center gap-2">
                <button
                  @click="pick('camera')"
                  class="w-full sm:w-auto min-h-10 px-4 py-2 bg-violet-500 hover:bg-violet-600 text-white text-[13px] sm:text-sm rounded-lg sm:rounded-xl font-medium transition-colors cursor-pointer inline-flex items-center justify-center gap-1.5"
                >
                  <Camera class="w-4 h-4" /> 拍照
                </button>
                <button
                  @click="pick('gallery')"
                  class="w-full sm:w-auto min-h-10 px-4 py-2 bg-slate-100 hover:bg-slate-200 text-slate-600 text-[13px] sm:text-sm rounded-lg sm:rounded-xl font-medium transition-colors cursor-pointer inline-flex items-center justify-center gap-1.5"
                >
                  <ImageIcon class="w-4 h-4" /> 从相册选择
                </button>
              </div>
            </div>
            <div class="rounded-xl bg-slate-50 px-3 py-2.5 text-[11px] sm:text-xs text-slate-500 leading-relaxed">
              拍摄提示：填满取景框、保持票面平整、避开反光，一张图只拍一张彩票。系统会先检查清晰度并去掉多余边缘，识别结果必须人工核对后导入。
            </div>
            <div v-if="scanError" class="rounded-lg bg-red-50 border border-red-200 px-3 py-2 text-xs text-red-600">{{ scanError }}</div>
          </div>

          <!-- 图片处理中 -->
          <div v-else-if="preparing" class="py-8 flex flex-col items-center gap-2 text-slate-500">
            <Loader2 class="w-5 h-5 animate-spin text-violet-500" />
            <span class="text-sm">正在检查图片质量…</span>
          </div>

          <!-- 识别前确认 -->
          <div v-else-if="prepared && !result && !scanning" class="space-y-3">
            <img :src="previewUrl" alt="彩票照片预览" class="max-h-72 mx-auto rounded-xl border border-slate-200" />
            <div class="flex flex-wrap items-center justify-center gap-2 text-[11px] text-slate-400">
              <span>{{ prepared.width }} × {{ prepared.height }}</span>
              <span v-if="prepared.trimmed" class="px-2 py-0.5 rounded bg-emerald-50 text-emerald-600">已自动去掉多余边缘</span>
            </div>
            <div v-if="prepared.quality.warnings.length" class="space-y-1">
              <div v-for="w in prepared.quality.warnings" :key="w" class="flex items-start gap-2 text-xs text-amber-700 bg-amber-50 rounded-lg px-3 py-2">
                <AlertCircle class="w-3.5 h-3.5 shrink-0 mt-0.5" />
                <span>{{ w }}</span>
              </div>
            </div>
            <div v-if="scanError" class="text-xs text-red-600 bg-red-50 border border-red-200 rounded-lg px-3 py-2">{{ scanError }}</div>
            <div class="flex gap-2">
              <button @click="reset" class="flex-1 min-h-10 px-3 py-2 text-slate-600 hover:bg-slate-100 rounded-lg text-[13px] font-medium cursor-pointer">重新选择</button>
              <button @click="startRecognize" class="flex-1 min-h-10 px-3 py-2 bg-violet-500 hover:bg-violet-600 text-white rounded-lg text-[13px] font-medium cursor-pointer">开始识别</button>
            </div>
          </div>

          <!-- 识别中 -->
          <div v-else-if="scanning" class="space-y-3">
            <img :src="previewUrl" alt="彩票照片" class="max-h-56 mx-auto rounded-xl border border-slate-100" />
            <div class="flex items-center justify-center gap-2 py-5 text-slate-500">
              <Loader2 class="w-4.5 h-4.5 animate-spin text-violet-500" />
              <span class="text-sm">AI 识别中，通常需要几秒钟…</span>
            </div>
          </div>

          <!-- 识别结果 -->
          <div v-else class="space-y-4">
            <div class="flex items-start gap-3">
              <img :src="previewUrl" alt="彩票照片" class="w-20 h-20 object-cover rounded-xl border border-slate-100 shrink-0" />
              <div class="flex-1 min-w-0 space-y-1.5">
                <div class="flex flex-wrap items-center gap-2">
                  <span v-if="result && result.valid_count > 0" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-xs font-medium bg-emerald-50 text-emerald-600">
                    <CheckCircle class="w-3.5 h-3.5" /> 识别 {{ result.valid_count }} 注
                  </span>
                  <span v-if="result && result.invalid_count > 0" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-xs font-medium bg-amber-50 text-amber-600">
                    <AlertCircle class="w-3.5 h-3.5" /> {{ result.invalid_count }} 注需核对
                  </span>
                  <span v-if="result && result.needs_review" class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-xs font-medium bg-amber-50 text-amber-700">
                    <AlertCircle class="w-3.5 h-3.5" /> 需要人工复核
                  </span>
                  <span v-if="configModel" class="text-xs text-slate-400">{{ configModel }}</span>
                </div>
                <button
                  @click="reset"
                  class="inline-flex items-center gap-1.5 text-xs text-violet-500 hover:text-violet-600 cursor-pointer min-h-9"
                >
                  <RefreshCw class="w-3.5 h-3.5" /> 换一张照片
                </button>
              </div>
            </div>

            <!-- AI 提示 -->
            <div v-if="result && result.warnings.length > 0" class="space-y-1">
              <div v-for="(w, i) in result.warnings" :key="i" class="flex items-start gap-2 text-xs text-amber-600 bg-amber-50 rounded-lg px-3 py-1.5">
                <AlertCircle class="w-3.5 h-3.5 shrink-0 mt-0.5" />
                <span>{{ w }}</span>
              </div>
            </div>

            <div v-if="result && result.review_reasons.length > 0" class="rounded-lg bg-amber-50 border border-amber-100 px-3 py-2 space-y-1">
              <p class="text-xs font-medium text-amber-800">请重点核对</p>
              <p v-for="reason in result.review_reasons" :key="reason" class="text-[11px] text-amber-700 leading-relaxed">· {{ reason }}</p>
            </div>

            <!-- 彩种 / 期号 / 日期 / 倍数 -->
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
              <div>
                <label class="block text-sm font-medium text-slate-600 mb-1">彩种</label>
                <select v-model="game" class="w-full px-3 py-2.5 text-base sm:text-sm border border-slate-200 rounded-xl focus:outline-none focus:border-violet-400 cursor-pointer">
                  <option v-for="t in lotteryTypes" :key="t" :value="t">{{ t }}</option>
                </select>
              </div>
              <div>
                <label class="block text-sm font-medium text-slate-600 mb-1">期号<span class="text-red-500 ml-0.5">*</span></label>
                <input v-model="issue" placeholder="如 26124" class="w-full px-3 py-2.5 text-base sm:text-sm border border-slate-200 rounded-xl focus:outline-none focus:border-violet-400" />
              </div>
              <div>
                <label class="block text-sm font-medium text-slate-600 mb-1">购买日期</label>
                <input v-model="purchaseDate" type="date" class="w-full px-3 py-2.5 text-base sm:text-sm border border-slate-200 rounded-xl focus:outline-none focus:border-violet-400" />
              </div>
              <div>
                <label class="block text-sm font-medium text-slate-600 mb-1">倍数</label>
                <input v-model.number="multiple" type="number" min="1" max="99" class="w-full px-3 py-2.5 text-base sm:text-sm border border-slate-200 rounded-xl focus:outline-none focus:border-violet-400" />
              </div>
            </div>

            <label v-if="game === '大乐透'" class="inline-flex items-center gap-2 text-xs text-slate-600 min-h-8">
              <input v-model="append" type="checkbox" class="w-4 h-4 text-violet-500 border-slate-300 rounded focus:ring-violet-400 cursor-pointer" />
              追加投注（票面合计 3 元/注）
            </label>

            <!-- 号码行（可编辑） -->
            <div>
              <div class="flex items-center justify-between mb-1">
                <label class="block text-sm font-medium text-slate-600">识别号码（可修改）</label>
                <span class="text-xs" :class="failLines.length > 0 ? 'text-red-500' : 'text-emerald-600'">
                  {{ okLines.length }} 行可导入<template v-if="failLines.length > 0">，{{ failLines.length }} 行有问题</template>
                </span>
              </div>
              <textarea
                v-model="text"
                rows="6"
                class="w-full px-3 py-2.5 border border-slate-200 rounded-xl focus:outline-none focus:border-violet-400 font-mono text-sm leading-relaxed resize-y"
              ></textarea>
              <div v-if="failLines.length > 0" class="mt-1.5 space-y-1">
                <div v-for="l in failLines" :key="l.line" class="flex items-start gap-2 text-xs text-red-600 bg-red-50 rounded-lg px-3 py-1.5">
                  <span class="shrink-0 font-mono text-red-400">第{{ l.line }}行</span>
                  <span class="font-mono text-slate-500 break-all shrink-0 max-w-[40%] truncate" :title="l.raw">{{ l.raw }}</span>
                  <span>{{ l.error }}</span>
                </div>
              </div>
            </div>

            <!-- 识别错误 -->
            <div v-if="scanError" class="flex items-start gap-2 text-sm text-red-600 bg-red-50 border border-red-200 rounded-xl px-4 py-2.5">
              <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" />
              <span class="break-all">{{ scanError }}</span>
              <button @click="reset" class="ml-auto shrink-0 text-xs text-red-500 underline cursor-pointer min-h-8">重拍</button>
            </div>

            <label v-if="requiresConfirmation" class="flex items-start gap-2 rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-800 cursor-pointer">
              <input v-model="confirmed" type="checkbox" class="mt-0.5 w-4 h-4 text-amber-600 border-amber-300 rounded focus:ring-amber-400 cursor-pointer" />
              <span>我已对照原图逐注核对彩种、期号、日期、倍数、追加状态和全部号码</span>
            </label>
          </div>
        </template>
      </div>

      <!-- 底部操作 -->
      <div v-if="configured && result" class="sticky bottom-0 bg-white border-t border-slate-100 px-5 sm:px-6 py-3.5 flex items-center justify-between gap-3 rounded-b-2xl shrink-0">
        <span class="text-sm text-slate-500">
          共 <strong class="text-slate-700">{{ lineResult.totalBets }}</strong> 注可导入
        </span>
        <div class="flex gap-2.5">
          <button @click="reset" class="px-4 py-2.5 text-slate-600 hover:bg-slate-100 rounded-xl text-sm font-medium transition-colors cursor-pointer">重拍</button>
          <button
            @click="goImport"
            :disabled="!canContinue"
            class="px-5 py-2.5 bg-violet-500 hover:bg-violet-600 text-white text-sm rounded-xl font-medium transition-colors cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
          >
            去批量导入（{{ okLines.length }} 行）
          </button>
        </div>
      </div>
      <div v-else-if="configured && !result && !scanning && !previewUrl" class="sticky bottom-0 bg-white border-t border-slate-100 px-5 sm:px-6 py-3.5 rounded-b-2xl shrink-0 flex justify-end">
        <button @click="close" class="px-5 py-2.5 text-slate-600 hover:bg-slate-100 rounded-xl text-sm font-medium transition-colors cursor-pointer">取消</button>
      </div>
    </div>

    <!-- 隐藏的文件选择：拍照 / 相册 -->
    <input ref="cameraInput" type="file" accept="image/*" capture="environment" class="hidden" @change="onFileChange" />
    <input ref="fileInput" type="file" accept="image/*" class="hidden" @change="onFileChange" />
  </div>
</template>
