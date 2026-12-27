<script setup>
import { NAlert, NButton, NCode, NEmpty, NInput, NTab, NTabs, NTag } from 'naive-ui'
import { ArrowRight, Code2 } from 'lucide-vue-next'

defineProps({
  isDemo: { type: Boolean, default: false },
  policyTab: { type: String, required: true },
  policy: { type: String, required: true },
  savedPolicy: { type: String, required: true },
  grants: { type: Array, default: null },
  policyDirty: { type: Boolean, default: false },
  validationError: { type: String, default: '' }
})

const emit = defineEmits(['update:policyTab', 'update:policy'])
</script>

<template>
  <n-tabs :value="policyTab" @update:value="v => emit('update:policyTab', v)" type="line" class="main-tabs">
    <n-tab role="tab" tabindex="0" @keydown.enter="$event.currentTarget.click()" @keydown.space.prevent="$event.currentTarget.click()" name="rules" tab="规则概览" />
    <n-tab role="tab" tabindex="0" @keydown.enter="$event.currentTarget.click()" @keydown.space.prevent="$event.currentTarget.click()" name="source" tab="策略源码" />
    <n-tab role="tab" tabindex="0" @keydown.enter="$event.currentTarget.click()" @keydown.space.prevent="$event.currentTarget.click()" name="changes" tab="变更预览" />
  </n-tabs>
  <n-alert v-if="validationError" type="error" :bordered="false" class="policy-validation-alert" data-testid="policy-error">
    {{ validationError }}
  </n-alert>
  <div class="policy-layout">
    <div class="policy-main">
      <div class="editor-heading">
        <span><Code2 :size="15" />Grants · {{ policyTab === 'rules' ? '只读概览' : '策略源码' }}</span>
        <n-tag :bordered="false" size="small" :type="policyDirty ? 'warning' : 'default'">
          {{ policyDirty ? '有未保存修改' : '草稿已保存' }}
        </n-tag>
      </div>
      <template v-if="policyTab === 'rules'">
        <div v-for="(g, i) in grants" :key="i" class="grant-row">
          <div class="grant-index">{{ String(i + 1).padStart(2, '0') }}</div>
          <div class="grant-content">
            <div class="grant-meta">
              允许访问
              <n-tag size="small" :bordered="false" type="info">GRANT</n-tag>
            </div>
            <div class="grant-flow">
              <n-tag v-for="s in g.src" :key="s" :bordered="false">{{ s }}</n-tag>
              <ArrowRight :size="16" />
              <n-tag v-for="d in g.dst" :key="d" :bordered="false" type="info">{{ d }}</n-tag>
            </div>
            <div class="grant-ports">IP / 协议端口 <code>{{ g.ip.join(', ') }}</code></div>
          </div>
        </div>
        <n-alert v-if="grants === null" type="info">
          策略可能包含 HuJSON 注释，请使用源码编辑；概览无法解析不代表策略无效。
        </n-alert>
        <n-empty
          v-else-if="!grants.length"
          :description="!policy.trim() ? '尚无策略记录，请在源码中创建并校验；空策略不代表默认隔离。' : '当前草稿没有允许规则'"
        />
        <n-button text type="primary" class="edit-source-button" @click="emit('update:policyTab', 'source')">
          在源码中编辑
          <template #icon><ArrowRight :size="15" /></template>
        </n-button>
      </template>
      <n-input
        v-else-if="policyTab === 'source'"
        :value="policy"
        @update:value="v => emit('update:policy', v)"
        type="textarea"
        :autosize="{ minRows: 19, maxRows: 30 }"
        class="policy-code"
        :input-props="{ spellcheck: false, 'aria-label': 'Grants 策略 JSON' }"
        data-testid="policy-editor"
      />
      <div v-else class="diff-view">
        <div>
          <h4>已保存草稿</h4>
          <n-code :code="savedPolicy" language="json" word-wrap />
        </div>
        <div>
          <h4>当前草稿</h4>
          <n-code :code="policy" language="json" word-wrap />
        </div>
      </div>
      <div class="editor-footer">
        {{ isDemo ? '仅保存演示草稿，不发布到 Headscale。' : '发布前请检查变更；file 模式仅允许读取。' }}
      </div>
    </div>
  </div>
</template>
