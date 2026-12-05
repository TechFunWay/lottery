<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Heart, X } from 'lucide-vue-next'
import api from './api'
import NavBar from './components/NavBar.vue'
import SupportModal from './components/SupportModal.vue'
import { getSupportState, markBannerDismissed, markSupported, markVersionPrompted, shouldAutoPrompt, shouldShowBanner } from './utils/support'

const route = useRoute()
const isLoginPage = computed(() => route.path === '/login')
const showSupportModal = ref(false)

// ===== 赞赏支持状态 =====
const currentUserRole = ref('')
const appVersion = ref('')
const initialSupportState = getSupportState()
const supportedVersion = ref(initialSupportState.supportedVersion)
const supportedForever = ref(initialSupportState.supportedForever)
const autoPromptVersion = ref(initialSupportState.autoPromptVersion)
const donateBannerDismissedVersion = ref(initialSupportState.bannerDismissedVersion)
const supportState = computed(() => ({
  supportedVersion: supportedVersion.value,
  supportedForever: supportedForever.value,
  autoPromptVersion: autoPromptVersion.value,
  bannerDismissedVersion: donateBannerDismissedVersion.value,
}))

// 顶部横幅：管理员可见；当前版本已支持或关闭后隐藏，升级后重新出现
const showDonateBanner = computed(() => {
  return !isLoginPage.value
    && currentUserRole.value === 'admin'
    && shouldShowBanner(supportState.value, appVersion.value)
})

const dismissDonateBanner = () => {
  markVersionPrompted(appVersion.value)
  markBannerDismissed(appVersion.value)
  autoPromptVersion.value = appVersion.value
  donateBannerDismissedVersion.value = appVersion.value
}

// 自动弹窗：每个版本首次进入弹一次；版本号获取失败时不弹。
const scheduleSupportModal = () => {
  if (isLoginPage.value || currentUserRole.value !== 'admin') return
  if (!shouldAutoPrompt(supportState.value, appVersion.value)) return
  markVersionPrompted(appVersion.value)
  autoPromptVersion.value = appVersion.value
  showSupportModal.value = true
}

const openSupportModal = () => {
  dismissDonateBanner()
  showSupportModal.value = true
}

const initDonate = async () => {
  try {
    const userStr = localStorage.getItem('user')
    currentUserRole.value = userStr ? (JSON.parse(userStr)?.role || '') : ''
  } catch { currentUserRole.value = '' }
  if (isLoginPage.value || currentUserRole.value !== 'admin') return
  try {
    // 走 API 客户端（baseURL 已含飞牛网关前缀），原生 axios 的绝对路径在网关部署下会打到宿主系统
    const res = await api.get('/version') as { version?: string }
    appVersion.value = res?.version || ''
  } catch { /* 版本接口失败不影响使用 */ }
  setTimeout(() => scheduleSupportModal(), 1500)
}

// SPA 内登录后不会重新挂载 App：离开登录页时补一次初始化（仅一次）
const donateInited = ref(false)
initDonate()
watch(isLoginPage, (loginPage, wasLoginPage) => {
  if (wasLoginPage && !loginPage && !donateInited.value) {
    donateInited.value = true
    initDonate()
  }
})

// 关闭弹窗（暂不支持 / ✕ / 点遮罩）：同版本不再自动弹出
const onSupportDismiss = () => {
  showSupportModal.value = false
  markVersionPrompted(appVersion.value)
  autoPromptVersion.value = appVersion.value
}

// 已支持意图：立即永久记住，即使后续金额上报失败也不再自动提示
const onSupportIntent = () => {
  markSupported(appVersion.value)
  supportedVersion.value = appVersion.value
  supportedForever.value = true
}

// 已支持上报成功：关闭弹窗并再次确保永久标记存在
const onSupportConfirmed = () => {
  onSupportIntent()
  showSupportModal.value = false
}
</script>

<template>
  <div class="min-h-screen bg-slate-50">
    <NavBar v-if="!isLoginPage" />

    <main :class="isLoginPage ? 'pb-8' : 'pt-20 pb-8 px-4 sm:px-6 lg:px-8'">
      <div :class="isLoginPage ? '' : 'max-w-7xl mx-auto'">
        <!-- 赞赏横幅：管理员可见，当前版本已支持或关闭后隐藏，升级后重新出现 -->
        <div
          v-if="!isLoginPage && showDonateBanner"
          class="flex items-center justify-between gap-2 px-3 py-2 mb-3 rounded-xl bg-gradient-to-r from-indigo-500 to-violet-500 text-white text-xs sm:text-sm shadow-md"
        >
          <span class="min-w-0 truncate">☕ 免费无广告，数据在本机；喜欢请喝咖啡</span>
          <span class="flex items-center gap-2 shrink-0">
            <button
              class="underline underline-offset-2 hover:opacity-80"
              @click="openSupportModal"
            >去赞赏</button>
            <button class="hover:opacity-80" title="关闭" @click="dismissDonateBanner">
              <X class="w-4 h-4" />
            </button>
          </span>
        </div>
        <router-view />
      </div>
    </main>

    <!-- 支持按钮 -->
    <button
      v-if="!isLoginPage"
      @click="openSupportModal"
      class="fixed bottom-6 right-6 z-40 flex items-center gap-2 px-4 py-2.5 bg-white/80 backdrop-blur-sm text-slate-700 rounded-full shadow-lg border border-slate-200 hover:bg-white hover:shadow-xl hover:scale-105 transition-all duration-200"
    >
      <Heart class="w-4 h-4 text-rose-500" />
      <span class="text-sm font-medium">支持</span>
    </button>

    <!-- 支持弹窗 -->
    <SupportModal
      v-model="showSupportModal"
      show-actions
      @intent="onSupportIntent"
      @dismiss="onSupportDismiss"
      @supported="onSupportConfirmed"
    />
  </div>
</template>
