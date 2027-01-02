import { useCallback, useEffect, useLayoutEffect, useRef } from 'react';

interface UseFocusTrapOptions {
    isActive: boolean;
    onEscape?: () => void;
    lockBodyScroll?: boolean;
    restoreFocus?: boolean;
}

const FOCUSABLE =
    'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"]), [role="button"], [role="menuitem"]';

/**
 * Every active trap. Only one of them owns Escape and Tab, so a dialog opened
 * from inside another answers a keypress on its own and the one underneath stays
 * open. Module-level because the traps are independent React components with no
 * shared state; the topmost layer is picked by document order, since React runs
 * child effects before parent effects and effect order alone cannot tell two
 * dialogs mounted in the same commit apart.
 */
const activeTraps: { id: symbol; container: HTMLElement }[] = [];

/**
 * Body scroll locks, counted rather than saved per trap. Two layers closing in
 * the same commit (a pop-up and the confirm stacked on it, after "Discard") run
 * their cleanups in tree order, so a per-trap save/restore would write the
 * second layer's `hidden` back last and leave the page unscrollable until a
 * reload. Only the first lock saves the page's own value, and only the last
 * one restores it.
 */
const scrollLock = { count: 0, originalOverflow: '' };

function acquireScrollLock() {
    if (scrollLock.count === 0) {
        scrollLock.originalOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
    }
    scrollLock.count += 1;
}

function releaseScrollLock() {
    scrollLock.count = Math.max(0, scrollLock.count - 1);
    if (scrollLock.count === 0) document.body.style.overflow = scrollLock.originalOverflow;
}

const FORM_CONTROLS = new Set(['BUTTON', 'INPUT', 'SELECT', 'TEXTAREA']);

/**
 * Enabled and painted: `disabled` controls, controls inside a disabled
 * `fieldset`, and `[hidden]`/`aria-hidden` subtrees are all unreachable by Tab.
 */
function isTabbable(el: HTMLElement): boolean {
    if ((el as HTMLButtonElement).disabled) return false;
    // A disabled fieldset switches its form controls off too, which the
    // selector above cannot see.
    if (FORM_CONTROLS.has(el.tagName) && el.closest('fieldset[disabled]')) return false;
    if (el.hasAttribute('hidden') || el.getAttribute('aria-hidden') === 'true') return false;
    if (el.closest('[hidden], [aria-hidden="true"]')) return false;
    return true;
}

/** Escape shuts the open list of a select box and nothing else. */
function inOpenList(target: EventTarget | null) {
    const box = target instanceof Element ? target.closest('select') : null;
    try {
        return !!box?.matches(':open');
    } catch {
        return false; // a browser without :open
    }
}

/**
 * jsdom (and SSR) has no layout, so every element reports zero client rects and
 * `offsetParent === null`; reading that as "hidden" would leave every dialog
 * with an empty focusable set. Ask the container whether there is layout at all
 * and only then read the geometry.
 */
function hasLayout(el: HTMLElement | null): boolean {
    if (!el) return false;
    const rect = el.getBoundingClientRect();
    return rect.width > 0 || rect.height > 0;
}

function isPainted(el: HTMLElement, layoutAvailable: boolean): boolean {
    if (el === document.activeElement) return true; // focused ⇒ on screen
    if (el.getClientRects().length > 0) return true;
    // `position: fixed`/`absolute` inside a positioned ancestor has no offsetParent.
    if (el.offsetParent !== null) return true;
    return !layoutAvailable;
}

function tabbable(container: HTMLElement): HTMLElement[] {
    const layoutAvailable = hasLayout(container);
    return Array.from(container.querySelectorAll<HTMLElement>(FOCUSABLE)).filter(
        (el) => isTabbable(el) && isPainted(el, layoutAvailable)
    );
}

export function useFocusTrap({
    isActive,
    onEscape,
    lockBodyScroll = false,
    restoreFocus = false
}: UseFocusTrapOptions) {
    const containerRef = useRef<HTMLDivElement>(null);
    const previousActiveElement = useRef<HTMLElement | null>(null);
    // Callers pass a fresh onEscape every render; reading it through a ref
    // keeps the trap effect below from re-running (and re-focusing the first
    // field) on every keystroke in the dialog.
    const onEscapeRef = useRef(onEscape);
    useEffect(() => { onEscapeRef.current = onEscape; });

    const restoreFocusToOpener = useCallback(() => {
        const target = previousActiveElement.current;
        // A conditional parent may have removed the opener with the dialog; then
        // there is nothing to return to and focusing a dead node does nothing.
        if (target && target.isConnected) target.focus();
    }, []);

    // Capture the opener before anything moves focus. A layout effect runs in
    // the same commit as the opening render, i.e. before the deferred focus
    // below and before any native `autoFocus`, which is what made the phrase
    // dialog capture its own input instead of the row action that opened it.
    useLayoutEffect(() => {
        if (isActive && restoreFocus) {
            previousActiveElement.current = document.activeElement as HTMLElement | null;
        }
    }, [isActive, restoreFocus]);

    // Restore focus when the trap deactivates (the dialog stays mounted).
    useEffect(() => {
        if (!isActive && restoreFocus) restoreFocusToOpener();
    }, [isActive, restoreFocus, restoreFocusToOpener]);

    // Handle body scroll lock
    useEffect(() => {
        if (!isActive || !lockBodyScroll) return;

        acquireScrollLock();
        return releaseScrollLock;
    }, [isActive, lockBodyScroll]);

    // Runs once per activation: focus the first field, trap Tab, handle Escape.
    useEffect(() => {
        if (!isActive) return;

        const container = containerRef.current;
        if (!container) return;

        const layer = Symbol('focus-trap');
        activeTraps.push({ id: layer, container });
        // The layer painted last in the document is the one on top. Traps whose
        // container is hidden by CSS are skipped: they keep their listener so
        // they wake up again, but they own nothing, and a hidden layer later in
        // the document (a phone menu left open past its breakpoint) must not
        // shadow the dialog the user is looking at.
        const isTopmost = () => {
            const layoutAvailable = hasLayout(document.body);
            const live = activeTraps.filter(
                (t) => t.container.isConnected && isPainted(t.container, layoutAvailable)
            );
            if (live.length === 0) return false;
            const top = live.reduce(
                (a, b) =>
                    a.container.compareDocumentPosition(b.container) & Node.DOCUMENT_POSITION_FOLLOWING
                        ? b
                        : a
            );
            return top.container === container;
        };

        // A trap outlives its container's visibility: the drawer stays mounted
        // behind `lg:hidden` on a wide screen, the phone menu behind the
        // breakpoint it no longer fits. Both listeners sit on `document`, so an
        // invisible layer would otherwise eat every Tab and swallow the Escape
        // meant for what is actually on screen. Same question as the focusable
        // set: ask for the document's layout first, since jsdom and SSR report
        // none anywhere.
        const hidden = () => !isPainted(container, hasLayout(document.body));

        const focusables = () => tabbable(container);
        // Where focus lands once on open. A dialog whose first element is its
        // close button (a header close control, for instance) can ask for a
        // different field to start on; the Tab cycle below still uses the ends
        // of the enabled set, so every control stays reachable.
        const initialFocus = () => {
            const els = focusables();
            return els.find((el) => el.hasAttribute('data-dialog-initial-focus')) ?? els[0] ?? null;
        };

        // Focus the first element once the DOM has settled
        const focusTimeout = setTimeout(() => {
            const first = initialFocus();
            if (first) {
                first.focus();
                return;
            }
            // Nothing is tabbable (a form still loading, every field disabled):
            // keep focus on the panel so the layer still owns the keyboard.
            if (!container.hasAttribute('tabindex')) container.setAttribute('tabindex', '-1');
            container.focus();
        }, 0);

        const handleEscape = (e: KeyboardEvent) => {
            // A layer that already consumed the key (the EntityPicker popup, a
            // combobox, a nested menu) has called preventDefault. React's root is
            // the document in this app, so its synthetic handler and this native
            // listener both sit on `document`, where stopPropagation cannot hide
            // the event: defaultPrevented is the only signal that works.
            if (e.key !== 'Escape' || e.defaultPrevented || inOpenList(e.target) || !isTopmost() || hidden()) return;
            onEscapeRef.current?.();
        };

        // Content can change while open, so look the ends up on each Tab.
        const handleTabKey = (e: KeyboardEvent) => {
            if (e.key !== 'Tab' || e.defaultPrevented || !isTopmost() || hidden()) return;
            const els = focusables();
            if (els.length === 0) {
                // No control to move to: hold focus inside the dialog.
                e.preventDefault();
                return;
            }
            const firstEl = els[0];
            const lastEl = els[els.length - 1];
            const active = document.activeElement;
            const outside = active === null || active === container || !container.contains(active);

            if (outside) {
                // Focus drifted to the opener, the page behind, or the panel
                // itself; pull it back into the enabled set instead of letting
                // Tab walk the controls behind the modal. This is why the
                // listener below sits on the document: a keydown coming from the
                // opener never bubbles through the panel.
                e.preventDefault();
                (e.shiftKey ? lastEl : firstEl).focus();
                return;
            }
            if (e.shiftKey && active === firstEl) {
                e.preventDefault();
                lastEl.focus();
            } else if (!e.shiftKey && active === lastEl) {
                e.preventDefault();
                firstEl.focus();
            }
        };

        // Both on the document: Escape has to be caught wherever it is pressed,
        // and Tab has to be caught even when focus is outside the panel.
        document.addEventListener('keydown', handleEscape);
        document.addEventListener('keydown', handleTabKey);

        return () => {
            clearTimeout(focusTimeout);
            document.removeEventListener('keydown', handleEscape);
            document.removeEventListener('keydown', handleTabKey);
            const index = activeTraps.findIndex((t) => t.id === layer);
            if (index !== -1) activeTraps.splice(index, 1);
            // A conditionally mounted dialog disappears with the trap still
            // active, so the deactivation effect above never runs for it.
            if (restoreFocus) restoreFocusToOpener();
        };
    }, [isActive, restoreFocus, restoreFocusToOpener]);

    return containerRef;
}
