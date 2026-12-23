<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="flex items-center justify-between gap-3">
          <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('groupQuotas.hint') }}</p>
          <button class="btn btn-secondary" :disabled="loading" :title="t('common.refresh')" @click="loadQuotas">
            <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
          </button>
        </div>
      </template>

      <template #table>
        <div v-if="loading" class="py-12 text-center">
          <Icon name="refresh" size="lg" class="inline-block animate-spin text-gray-400" />
        </div>
        <div v-else-if="quotas.length === 0" class="py-12 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('groupQuotas.empty') }}
        </div>
        <div v-else class="grid gap-4 p-4 lg:grid-cols-2">
          <article
            v-for="quota in quotas"
            :key="quota.group_id"
            class="rounded-xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800"
          >
            <header class="flex items-start justify-between gap-3">
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="truncate font-semibold text-gray-900 dark:text-white">{{ quota.group_name }}</h3>
                  <span :class="['rounded-md border px-2 py-0.5 text-[11px] font-medium', platformBadgeClass(quota.platform)]">
                    {{ platformLabel(quota.platform) }}
                  </span>
                </div>
                <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
                  {{ t('groupQuotas.accounts', { known: quota.accounts_with_quota, total: quota.account_count }) }}
                </p>
              </div>
              <span :class="statusClass(quota.status)" class="shrink-0 rounded-full px-2 py-0.5 text-xs font-medium">
                {{ statusLabel(quota.status) }}
              </span>
            </header>

            <div v-if="quota.windows.length > 0" class="mt-4 space-y-3">
              <div v-for="window in quota.windows" :key="`${window.window}-${window.label || ''}`">
                <div class="mb-1 flex items-center justify-between text-xs">
                  <span class="font-medium text-gray-700 dark:text-gray-300">{{ windowLabel(window) }}</span>
                  <span class="text-gray-500 dark:text-dark-400">{{ formatPercent(window.remaining_percent) }}</span>
                </div>
                <div class="h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
                  <div
                    class="h-full rounded-full transition-all"
                    :class="quotaBarClass(window.remaining_percent)"
                    :style="{ width: `${Math.max(0, Math.min(100, window.remaining_percent))}%` }"
                  />
                </div>
                <p class="mt-1 text-[11px] text-gray-400 dark:text-dark-500">
                  {{ t('groupQuotas.knownAccounts', { count: window.known_accounts }) }}
                  <span v-if="window.reset_at"> · {{ t('groupQuotas.resetAt', { time: formatDate(window.reset_at) }) }}</span>
                </p>
              </div>
            </div>
            <p v-else class="mt-4 rounded-lg bg-gray-50 px-3 py-2 text-xs text-gray-500 dark:bg-dark-900/40 dark:text-dark-400">
              {{ t('groupQuotas.unknown') }}
            </p>

            <div v-if="quota.balances?.length" class="mt-4 flex flex-wrap gap-2">
              <span
                v-for="balance in quota.balances"
                :key="balance.currency"
                class="rounded-md bg-emerald-50 px-2 py-1 text-xs font-medium text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300"
              >
                {{ balance.currency }} {{ balance.balance.toFixed(2) }}
              </span>
            </div>
            <p v-if="quota.fetched_at" class="mt-3 text-[11px] text-gray-400 dark:text-dark-500">
              {{ t('groupQuotas.updatedAt', { time: formatDate(quota.fetched_at) }) }}
            </p>
          </article>
        </div>
      </template>
    </TablePageLayout>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import groupQuotasAPI, { type GroupQuotaSummary, type GroupQuotaWindow } from '@/api/groupQuotas'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { platformBadgeClass, platformLabel } from '@/utils/platformColors'

const { t } = useI18n()
const appStore = useAppStore()
const quotas = ref<GroupQuotaSummary[]>([])
const loading = ref(false)

function formatPercent(value: number): string {
  return `${Math.round(value)}%`
}

function formatDate(value: string): string {
  return new Date(value).toLocaleString()
}

function windowLabel(window: GroupQuotaWindow): string {
  const label = window.label ? ` · ${window.label}` : ''
  return `${window.window}${label}`
}

function statusLabel(status: string): string {
  if (status === 'available') return t('groupQuotas.status.available')
  if (status === 'partial') return t('groupQuotas.status.partial')
  return t('groupQuotas.status.unknown')
}

function statusClass(status: string): string {
  if (status === 'available') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  if (status === 'partial') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-400'
}

function quotaBarClass(value: number): string {
  if (value <= 10) return 'bg-red-500'
  if (value <= 30) return 'bg-amber-500'
  return 'bg-emerald-500'
}

async function loadQuotas() {
  loading.value = true
  try {
    quotas.value = await groupQuotasAPI.getAll()
  } catch (error: unknown) {
    appStore.showError(extractApiErrorMessage(error, t('groupQuotas.failedToLoad')))
  } finally {
    loading.value = false
  }
}

onMounted(loadQuotas)
</script>
