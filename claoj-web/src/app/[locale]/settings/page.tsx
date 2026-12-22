'use client';

import { useAuth } from '@/components/providers/AuthProvider';
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { User, Shield, Bell, Key, Globe, Download, AppWindow } from 'lucide-react';
import { cn } from '@/lib/utils';
import ProfileSettingsTab from '@/components/settings/ProfileSettingsTab';
import { PreferencesSection } from '@/components/settings/PreferencesSection';
import AccountSettingsTab from '@/components/settings/AccountSettingsTab';
import OAuthSettingsTab from '@/components/settings/OAuthSettingsTab';
import { useOAuthProviders } from '@/hooks/useOAuthProviders';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import NotificationSettingsTab from '@/components/settings/NotificationSettingsTab';
import APITokenSettingsTab from '@/components/settings/APITokenSettingsTab';
import DataExportSettingsTab from '@/components/settings/DataExportSettingsTab';
import ConnectedAppsSettingsTab from '@/components/settings/ConnectedAppsSettingsTab';
import WebAuthnSettings from '@/components/settings/WebAuthnSettings';

type ActiveTab = 'profile' | 'account' | 'oauth' | 'notifications' | 'api-token' | 'connected-apps' | 'data-export' | 'webauthn';

const ACTIVE_TABS: ActiveTab[] = ['profile', 'account', 'oauth', 'notifications', 'api-token', 'connected-apps', 'data-export', 'webauthn'];

export default function SettingsPage() {
    const { user } = useAuth();
    const t = useTranslations('Settings');
    const oauthProviders = useOAuthProviders();
    const searchParams = useSearchParams();
    // The OAuth callback returns here with ?tab=oauth after an account is
    // linked; an unknown value keeps the default tab. Read once, on the first
    // render, so switching tabs is not undone by the address bar.
    const [activeTab, setActiveTab] = useState<ActiveTab>(() => {
        const tab = searchParams?.get('tab');
        return tab && (ACTIVE_TABS as string[]).includes(tab) ? (tab as ActiveTab) : 'profile';
    });

    return (
        <div className="max-w-4xl mx-auto space-y-8 ">
            <header>
                <h1 className="text-3xl font-semibold tracking-tight">{t('title')}</h1>
                <p className="text-muted-foreground mt-1">{t('subtitle')}</p>
            </header>

            <div className="flex flex-col md:flex-row gap-8">
                {/* Sidebar Tabs. On phones the tabs become one horizontally
                    scrolling strip that bleeds to the edge of the page's px-4 gutter;
                    from `md` up it is today's vertical list. */}
                <aside className="w-full md:w-64 flex md:block gap-2 overflow-x-auto md:overflow-visible no-scrollbar -mx-4 px-4 md:mx-0 md:px-0 md:space-y-1">
                    <TabButton icon={User} label={t('profile')} active={activeTab === 'profile'} onClick={() => setActiveTab('profile')} />
                    <TabButton icon={Shield} label={t('account')} active={activeTab === 'account'} onClick={() => setActiveTab('account')} />
                    {oauthProviders.length > 0 && <TabButton icon={Globe} label={t('oauth')} active={activeTab === 'oauth'} onClick={() => setActiveTab('oauth')} />}
                    <TabButton icon={Bell} label={t('notifications')} active={activeTab === 'notifications'} onClick={() => setActiveTab('notifications')} />
                    <TabButton icon={Key} label={t('apiToken')} active={activeTab === 'api-token'} onClick={() => setActiveTab('api-token')} />
                    <TabButton icon={AppWindow} label={t('connectedApps')} active={activeTab === 'connected-apps'} onClick={() => setActiveTab('connected-apps')} />
                    <TabButton icon={Download} label={t('dataExport')} active={activeTab === 'data-export'} onClick={() => setActiveTab('data-export')} />
                    <TabButton icon={Shield} label={t('passkey')} active={activeTab === 'webauthn'} onClick={() => setActiveTab('webauthn')} />
                </aside>

                {/* Content Area */}
                <div className="flex-grow p-4 sm:p-8 rounded-md border bg-card shadow-sm">
                    {activeTab === 'profile' && (
                        <div className="space-y-10">
                            <ProfileSettingsTab />
                            <PreferencesSection />
                        </div>
                    )}
                    {activeTab === 'account' && <AccountSettingsTab />}
                    {activeTab === 'oauth' && <OAuthSettingsTab />}
                    {activeTab === 'notifications' && <NotificationSettingsTab />}
                    {activeTab === 'api-token' && <APITokenSettingsTab />}
                    {activeTab === 'connected-apps' && <ConnectedAppsSettingsTab />}
                    {activeTab === 'data-export' && <DataExportSettingsTab />}
                    {activeTab === 'webauthn' && <WebAuthnSettings />}
                </div>
            </div>
        </div>
    );
}

function TabButton({ icon: Icon, label, active, onClick }: { icon: React.ComponentType<{ size: number }>; label: string; active: boolean; onClick: () => void }) {
    const ref = useRef<HTMLButtonElement>(null);
    // From `md` up the tabs are a vertical list that is always fully visible.
    const isWide = useMediaQuery('(min-width: 48rem)');

    // On phones the strip scrolls sideways, so the active tab is scrolled into
    // view. `inline: 'nearest'` is a no-op when it already is, and matching
    // `block: 'nearest'` keeps the page itself from jumping.
    useEffect(() => {
        if (!active || isWide !== false) return;
        ref.current?.scrollIntoView?.({ inline: 'nearest', block: 'nearest' });
    }, [active, isWide]);

    return (
        <button
            ref={ref}
            onClick={onClick}
            className={cn(
                "w-auto shrink-0 md:w-full flex items-center gap-3 px-4 py-2.5 rounded-xl font-medium text-sm text-left transition-all",
                active
                    ? "bg-primary/10 text-primary"
                    : "hover:bg-muted text-muted-foreground"
            )}
        >
            <Icon size={18} />
            {label}
        </button>
    );
}
