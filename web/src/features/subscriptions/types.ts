/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { z } from 'zod'

// ============================================================================
// Subscription Plan Schema & Types
// ============================================================================

export const subscriptionBonusResourceSchema = z.object({
  resource_key: z.string(),
  resource_type: z.enum(['quota', 'image_count']),
  model_name: z.string(),
  display_name: z.string().optional(),
  amount: z.number(),
})

export type SubscriptionBonusResource = z.infer<
  typeof subscriptionBonusResourceSchema
>

export const subscriptionPlanSchema = z.object({
  id: z.number(),
  title: z.string(),
  subtitle: z.string().optional(),
  price_amount: z.number(),
  currency: z.string().default('CNY'),
  billing_ratio: z.number().optional(),
  duration_unit: z.enum(['year', 'month', 'day', 'hour', 'custom']),
  duration_value: z.number(),
  custom_seconds: z.number().optional(),
  quota_reset_period: z.enum(['never', 'daily', 'weekly', 'monthly', 'custom']),
  quota_reset_custom_seconds: z.number().optional(),
  enabled: z.boolean(),
  sale_enabled: z.boolean().optional(),
  sort_order: z.number(),
  allow_balance_pay: z.boolean().optional().default(true),
  allow_wallet_overflow: z.boolean().optional().default(true),
  max_purchase_per_user: z.number(),
  total_amount: z.number(),
  daily_amount: z.number().default(0),
  weekly_amount: z.number().default(0),
  monthly_amount: z.number().default(0),
  upgrade_group: z.string().optional(),
  downgrade_group: z.string().optional(),
  applicable_groups: z.array(z.string()).default([]),
  model_family: z.string().optional(),
  included_models: z.array(z.string()).optional(),
  badge_text: z.string().optional(),
  is_recommended: z.boolean().optional(),
  benefits: z.array(z.string()).optional(),
  bonus_resources: z.array(subscriptionBonusResourceSchema).optional(),
  stripe_price_id: z.string().optional(),
  creem_product_id: z.string().optional(),
  waffo_pancake_product_id: z.string().optional(),
})

export type SubscriptionPlan = z.infer<typeof subscriptionPlanSchema>

export interface PlanRecord {
  plan: SubscriptionPlan
}

// ============================================================================
// User Subscription Schema & Types
// ============================================================================

export const userSubscriptionSchema = z.object({
  id: z.number(),
  user_id: z.number(),
  plan_id: z.number(),
  status: z.string(),
  source: z.string().optional(),
  start_time: z.number(),
  end_time: z.number(),
  amount_total: z.number(),
  amount_used: z.number(),
  daily_amount: z.number().optional(),
  daily_used: z.number().optional(),
  daily_reset_time: z.number().optional(),
  weekly_amount: z.number().optional(),
  weekly_used: z.number().optional(),
  weekly_reset_time: z.number().optional(),
  monthly_amount: z.number().optional(),
  monthly_used: z.number().optional(),
  monthly_reset_time: z.number().optional(),
  applicable_groups: z.array(z.string()).optional(),
  next_reset_time: z.number().optional(),
  model_family: z.string().optional(),
  included_models: z.array(z.string()).optional(),
  resource_grants: z
    .array(
      subscriptionBonusResourceSchema.extend({
        used: z.number(),
      })
    )
    .optional(),
  allow_wallet_overflow: z.boolean().optional(),
})

export type UserSubscription = z.infer<typeof userSubscriptionSchema>

export interface UserSubscriptionRecord {
  subscription: UserSubscription
}

// ============================================================================
// API Request/Response Types
// ============================================================================

export interface ApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export interface PlanPayload {
  plan: Partial<SubscriptionPlan>
}

export interface SubscriptionPayRequest {
  plan_id: number
  payment_method?: string
}

export interface SubscriptionPayResponse {
  success: boolean
  message?: string
  data?: {
    // Stripe-style hosted checkout link.
    pay_link?: string
    // Waffo Pancake / Creem hosted checkout URL.
    checkout_url?: string
    // Pancake-only: order metadata + self-service buyer session token,
    // surfaced for future flows (refund / cancel from new-api's own UI).
    session_id?: string
    expires_at?: number | string
    order_id?: string
    token?: string
    token_expires_at?: number | string
  }
  url?: string
}

export interface CreateUserSubscriptionRequest {
  plan_id: number
  effective_start_time?: number
  import_usage?: boolean
  clear_wallet?: boolean
  confirm_over_limit?: boolean
}

export interface SubscriptionUsagePreview {
  user_id: number
  plan_id: number
  effective_start_time: number
  end_time: number
  applicable_groups: string[]
  amount_used: number
  daily_used: number
  weekly_used: number
  monthly_used: number
  amount_total: number
  daily_amount: number
  weekly_amount: number
  monthly_amount: number
  exceeds_amount_total: boolean
  exceeds_daily_amount: boolean
  exceeds_weekly_amount: boolean
  exceeds_monthly_amount: boolean
  exceeds_any_limit: boolean
  wallet_quota: number
  consume_log_enabled: boolean
}

export interface ResetUserSubscriptionsRequest {
  plan_id: number
  advance_reset_time: boolean
}

export interface ResetPlanSubscriptionsRequest {
  advance_reset_time: boolean
}

export interface SubscriptionResetResult {
  plan_id: number
  matched_count: number
  reset_count: number
  user_count: number
  advance_reset_time: boolean
}

// ============================================================================
// Self Subscription Data (user-facing)
// ============================================================================

export interface SelfSubscriptionData {
  billing_preference: string
  allow_wallet_overflow_after_quota?: boolean
  subscriptions: UserSubscriptionRecord[]
  all_subscriptions: UserSubscriptionRecord[]
}

// ============================================================================
// Dialog Types
// ============================================================================

export type SubscriptionsDialogType =
  | 'create'
  | 'update'
  | 'toggle-status'
  | 'reset-subscriptions'
