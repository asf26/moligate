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
import { useTranslation } from 'react-i18next'

import { Main } from '@/components/layout'
import {
  CardStaggerContainer,
  CardStaggerItem,
} from '@/components/page-transition'
import { useStatus } from '@/hooks/use-status'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { CheckinCalendarCard } from './components/checkin-calendar-card'
import { ContactSupportCard } from './components/contact-support-card'
import { LanguagePreferencesCard } from './components/language-preferences-card'
import { ProfileHeader } from './components/profile-header'
import { ProfileSecurityCard } from './components/profile-security-card'
import { ProfileSettingsCard } from './components/profile-settings-card'
import { SidebarModulesCard } from './components/sidebar-modules-card'
import { useProfile } from './hooks'

export function Profile() {
  const { t } = useTranslation()
  const { profile, loading, refreshProfile } = useProfile()
  const { status } = useStatus()
  const currentUser = useAuthStore((s) => s.auth.user)

  const checkinEnabled = status?.checkin_enabled === true
  const turnstileEnabled = !!(
    status?.turnstile_check && status?.turnstile_site_key
  )
  const turnstileSiteKey = status?.turnstile_site_key || ''
  const canConfigureSidebar =
    (currentUser?.role ?? 0) >= ROLE.ADMIN &&
    currentUser?.permissions?.sidebar_settings === true
  const showSideRail = true
  // Older cached status payloads lack these fields; the site default is on.
  const quotaRemindEnabled = status?.quota_remind_enabled !== false
  const quotaRemindThreshold = status?.quota_remind_threshold ?? 0

  return (
    <Main className='workspace-profile-page'>
      <div className='workspace-page-header shrink-0 px-4 pt-4 pb-3 sm:px-6 sm:pt-6 sm:pb-4 lg:px-8'>
        <h2 className='workspace-page-title text-xl font-semibold tracking-tight sm:text-2xl'>
          {t('Personal Settings')}
        </h2>
        <p className='workspace-page-description text-muted-foreground mt-1.5 text-sm'>
          {t('Personal settings and profile management.')}
        </p>
      </div>
      <div className='min-h-0 flex-1 overflow-auto px-4 pt-4 pb-5 sm:px-6 sm:pt-5 sm:pb-6 lg:px-8'>
        <CardStaggerContainer className='mx-auto flex w-full max-w-7xl flex-col gap-4 sm:gap-6'>
          <CardStaggerItem>
            <ProfileHeader profile={profile} loading={loading} />
          </CardStaggerItem>

          <CardStaggerItem>
            <div
              className={
                showSideRail
                  ? 'grid gap-4 sm:gap-5 xl:grid-cols-[minmax(0,1fr)_minmax(360px,0.46fr)] xl:items-start'
                  : 'grid gap-4 sm:gap-5'
              }
            >
              <div className='space-y-4 sm:space-y-6'>
                <div className='grid gap-4 sm:gap-5 lg:grid-cols-[minmax(320px,0.56fr)_minmax(0,1fr)] lg:items-stretch'>
                  <ContactSupportCard />
                  <ProfileSecurityCard
                    profile={profile}
                    loading={loading}
                    compact
                  />
                </div>
                <ProfileSettingsCard
                  profile={profile}
                  loading={loading}
                  onProfileUpdate={refreshProfile}
                  quotaRemindEnabled={quotaRemindEnabled}
                  quotaRemindThreshold={quotaRemindThreshold}
                />
                <LanguagePreferencesCard
                  profile={profile}
                  onProfileUpdate={refreshProfile}
                />
              </div>

              {showSideRail && (
                <div className='space-y-4 sm:space-y-6 xl:sticky xl:top-6'>
                  {checkinEnabled && (
                    <CheckinCalendarCard
                      checkinEnabled={checkinEnabled}
                      turnstileEnabled={turnstileEnabled}
                      turnstileSiteKey={turnstileSiteKey}
                    />
                  )}
                  {canConfigureSidebar && <SidebarModulesCard />}
                </div>
              )}
            </div>
          </CardStaggerItem>
        </CardStaggerContainer>
      </div>
    </Main>
  )
}
