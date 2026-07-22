<script setup lang="ts">
import { Check, Circle, Loader, X } from '@lucide/vue'
import type { MailStage } from '../../model/mail'
import { MAIL_STAGES, type StageStatus } from '../../store/mail-sender'

defineProps<{
  statuses: Record<MailStage, StageStatus>
}>()

const statusIcon = {
  pending: Circle,
  active: Loader,
  done: Check,
  error: X,
}

const statusClass: Record<StageStatus, string> = {
  pending: 'border-border bg-surface text-ink-muted',
  active: 'border-primary bg-primary-subtle text-primary',
  done: 'border-success bg-success-bg text-success',
  error: 'border-danger bg-danger-bg text-danger',
}
</script>

<template>
  <div class="grid gap-2 border-b border-border p-5">
    <span class="text-xs font-semibold uppercase tracking-label text-ink-secondary">Aşamalar</span>
    <div class="flex flex-wrap gap-2">
      <div
        v-for="stage in MAIL_STAGES"
        :key="stage.key"
        class="flex items-center gap-2 rounded-sm border px-2.5 py-1.5 transition-colors"
        :class="statusClass[statuses[stage.key]]"
        :title="stage.hint"
      >
        <component
          :is="statusIcon[statuses[stage.key]]"
          :size="14"
          :class="statuses[stage.key] === 'active' ? 'animate-spin' : ''"
        />
        <span class="text-xs font-semibold">{{ stage.title }}</span>
      </div>
    </div>
  </div>
</template>
