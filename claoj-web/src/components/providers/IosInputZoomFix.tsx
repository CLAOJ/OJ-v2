'use client';

import { useEffect } from 'react';

/**
 * iOS Safari zooms the page in whenever a field with text under 16px gets
 * focus (every search box here, and the code editor) and never zooms back
 * out. maximum-scale=1 stops that; on iOS it does not block pinch zoom, which
 * Safari always allows. Other browsers would honour it as a zoom lock, so the
 * tag is changed on iOS only.
 */
export function IosInputZoomFix() {
    useEffect(() => {
        const ios = /iPad|iPhone|iPod/.test(navigator.userAgent)
            || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
        if (!ios) return;
        const meta = document.querySelector<HTMLMetaElement>('meta[name="viewport"]');
        if (meta && !meta.content.includes('maximum-scale')) meta.content += ', maximum-scale=1';
    }, []);
    return null;
}
