import { apiClient } from './client'

export interface GroupQuotaWindow {
  window: string
  label?: string
  remaining_percent: number
  known_accounts: number
  reset_at?: string
}

export interface GroupQuotaBalance {
  currency: string
  balance: number
}

export interface GroupQuotaSummary {
  group_id: number
  group_name: string
  platform: string
  account_count: number
  accounts_with_quota: number
  status: 'available' | 'partial' | 'unknown' | string
  windows: GroupQuotaWindow[]
  balances?: GroupQuotaBalance[]
  fetched_at?: string
}

export async function getAll(): Promise<GroupQuotaSummary[]> {
  const { data } = await apiClient.get<GroupQuotaSummary[]>('/groups/quotas')
  return data
}

export const groupQuotasAPI = { getAll }

export default groupQuotasAPI
