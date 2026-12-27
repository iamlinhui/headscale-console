<script setup>
import { NAlert, NButton, NForm, NFormItem, NInput } from 'naive-ui'
import { ArrowRight, Network, RefreshCw } from 'lucide-vue-next'

defineProps({
  loginForm: { type: Object, required: true },
  bootError: { type: String, default: '' },
  loginBusy: { type: Boolean, default: false },
  loginError: { type: String, default: '' },
  captchaChallenge: { type: Object, default: null },
  captchaBusy: { type: Boolean, default: false },
  captchaError: { type: String, default: '' }
})

const emit = defineEmits(['login', 'restore', 'refresh-captcha'])
</script>

<template>
  <main class="login-screen">
    <header class="login-header">
      <a class="brand headscale-brand" href="#" aria-label="Headscale Console">
        <span class="brand-symbol"><Network :size="24" /></span>
        <span>Headscale</span>
      </a>
    </header>
    <div class="login-layout">
      <section class="login-panel">
        <div class="login-form-title">
          <h2>登录控制台</h2>
          <p>使用控制台账号登录</p>
        </div>
        <n-alert v-if="bootError" type="error" :bordered="false" class="login-alert">
          {{ bootError }}
          <n-button text type="primary" @click="emit('restore')">重试连接</n-button>
        </n-alert>
        <n-form :model="loginForm" label-placement="top" @submit.prevent="emit('login')">
          <n-form-item label="账号">
            <n-input
              v-model:value="loginForm.username"
              name="username"
              placeholder="输入控制台账号"
              autocomplete="username"
              :disabled="loginBusy"
              data-testid="login-username"
            />
          </n-form-item>
          <n-form-item label="密码">
            <n-input
              v-model:value="loginForm.password"
              name="password"
              type="password"
              show-password-on="click"
              placeholder="输入密码"
              autocomplete="current-password"
              :disabled="loginBusy"
              data-testid="login-password"
            />
          </n-form-item>
          <n-form-item label="图形验证码">
            <div class="captcha-row">
              <n-input
                v-model:value="loginForm.captcha"
                placeholder="输入图中字符"
                :disabled="loginBusy || captchaBusy || !captchaChallenge"
                :maxlength="6"
                :input-props="{ autocomplete: 'off', spellcheck: false, 'aria-label': '图形验证码' }"
                data-testid="login-captcha"
              />
              <button
                class="captcha-image"
                type="button"
                :disabled="loginBusy || captchaBusy"
                @click="emit('refresh-captcha')"
                aria-label="刷新图形验证码"
                title="点击换图"
                data-testid="captcha-refresh"
              >
                <img
                  v-if="captchaChallenge"
                  :src="captchaChallenge.image"
                  alt="图形验证码，点击换图"
                  width="120"
                  height="44"
                  data-testid="captcha-image"
                />
                <span v-if="captchaChallenge" class="captcha-refresh-hint" aria-hidden="true">
                  <RefreshCw :size="12" />
                </span>
                <span v-else>{{ captchaBusy ? '加载中…' : '点击重试' }}</span>
              </button>
            </div>
          </n-form-item>
          <div v-if="captchaError" class="login-error" role="status">{{ captchaError }}</div>
          <div v-if="loginError" class="login-error" role="alert">{{ loginError }}</div>
          <n-button
            attr-type="submit"
            type="primary"
            block
            :loading="loginBusy"
            size="large"
            data-testid="login-submit"
          >
            进入控制台
            <template #icon><ArrowRight :size="17" /></template>
          </n-button>
        </n-form>
      </section>
    </div>
  </main>
</template>
