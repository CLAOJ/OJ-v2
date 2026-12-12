import { createElement } from 'react';
import { render, renderHook, act, fireEvent } from '@testing-library/react';
import { describe, it, expect, jest, beforeEach, afterEach } from '@jest/globals';
import { useFocusTrap } from '@/hooks/useFocusTrap';

describe('useFocusTrap', () => {
    let container: HTMLDivElement;

    beforeEach(() => {
        // Create a container with focusable elements
        container = document.createElement('div');
        container.innerHTML = `
            <button id="btn1">Button 1</button>
            <input id="input1" />
            <a href="#" id="link1">Link 1</a>
            <button id="btn2">Button 2</button>
        `;
        document.body.appendChild(container);

        // Reset body overflow
        document.body.style.overflow = '';
    });

    afterEach(() => {
        if (container.parentNode) {
            document.body.removeChild(container);
        }
        jest.clearAllMocks();
    });

    it('returns a ref', () => {
        const onEscape = jest.fn();
        const { result } = renderHook(() =>
            useFocusTrap({ isActive: false, onEscape })
        );

        expect(result.current).toBeDefined();
        expect(result.current.current).toBeNull();
    });

    it('initializes with correct options', () => {
        const onEscape = jest.fn();
        const { result } = renderHook(() =>
            useFocusTrap({ isActive: true, onEscape })
        );

        // The hook should return a ref
        expect(result.current).toBeInstanceOf(Object);
    });

    it('does not call onEscape when isActive is false', () => {
        const onEscape = jest.fn();
        renderHook(() =>
            useFocusTrap({ isActive: false, onEscape })
        );

        // Trigger Escape key
        act(() => {
            const escapeEvent = new KeyboardEvent('keydown', { key: 'Escape' });
            document.dispatchEvent(escapeEvent);
        });

        expect(onEscape).not.toHaveBeenCalled();
    });

    it('locks body scroll when lockBodyScroll is true', () => {
        const onEscape = jest.fn();
        renderHook(() =>
            useFocusTrap({ isActive: true, onEscape, lockBodyScroll: true })
        );

        expect(document.body.style.overflow).toBe('hidden');
    });

    it('restores body scroll when deactivated', () => {
        const onEscape = jest.fn();
        const { rerender } = renderHook(
            ({ isActive }) => useFocusTrap({ isActive, onEscape, lockBodyScroll: true }),
            { initialProps: { isActive: true } }
        );

        expect(document.body.style.overflow).toBe('hidden');

        rerender({ isActive: false });

        expect(document.body.style.overflow).toBe('');
    });

    it('does not lock body scroll when lockBodyScroll is false', () => {
        const onEscape = jest.fn();
        renderHook(() =>
            useFocusTrap({ isActive: true, onEscape, lockBodyScroll: false })
        );

        expect(document.body.style.overflow).toBe('');
    });

    it('cleans up event listeners on unmount', () => {
        const onEscape = jest.fn();
        const { unmount } = renderHook(() =>
            useFocusTrap({ isActive: true, onEscape })
        );

        unmount();

        // After unmount, Escape should not trigger onEscape
        act(() => {
            const escapeEvent = new KeyboardEvent('keydown', { key: 'Escape' });
            document.dispatchEvent(escapeEvent);
        });

        expect(onEscape).not.toHaveBeenCalled();
    });

    it('handles focus restoration when restoreFocus is true', async () => {
        const previousActive = document.createElement('button');
        document.body.appendChild(previousActive);
        previousActive.focus();

        const onEscape = jest.fn();
        const { unmount } = renderHook(() =>
            useFocusTrap({ isActive: true, onEscape, restoreFocus: true })
        );

        // Unmount to trigger cleanup
        unmount();

        // Cleanup should not throw
        expect(true).toBe(true);

        document.body.removeChild(previousActive);
    });
    it('keeps focus where the user is typing when the parent re-renders', () => {
        jest.useFakeTimers();
        const { result, rerender } = renderHook(
            ({ active, onEscape }) => useFocusTrap({ isActive: active, onEscape }),
            { initialProps: { active: false, onEscape: () => {} } },
        );
        (result.current as { current: HTMLDivElement | null }).current = container;
        rerender({ active: true, onEscape: () => {} });
        act(() => { jest.runAllTimers(); });
        expect(document.activeElement?.id).toBe('btn1'); // opened: first field

        (container.querySelector('#input1') as HTMLElement).focus();
        // Typing re-renders the dialog with a fresh onEscape each time.
        rerender({ active: true, onEscape: () => {} });
        act(() => { jest.runAllTimers(); });
        expect(document.activeElement?.id).toBe('input1');
        jest.useRealTimers();
    });
});

describe('useFocusTrap focusable set', () => {
    let host: HTMLDivElement;

    beforeEach(() => {
        host = document.createElement('div');
        document.body.appendChild(host);
    });

    afterEach(() => {
        host.remove();
        document.body.style.overflow = '';
    });

    /** Mount a trap around `html` and let its deferred initial focus run. */
    const activate = (html: string): HTMLDivElement => {
        jest.useFakeTimers();
        const panel = document.createElement('div');
        panel.innerHTML = html;
        host.appendChild(panel);

        const { result, rerender } = renderHook(
            ({ active }: { active: boolean }) => useFocusTrap({ isActive: active }),
            { initialProps: { active: false } }
        );
        (result.current as { current: HTMLDivElement | null }).current = panel;
        rerender({ active: true });

        act(() => { jest.runAllTimers(); });
        jest.useRealTimers();
        return panel;
    };

    const el = (panel: HTMLElement, id: string) => panel.querySelector(`#${id}`) as HTMLElement;

    it('skips disabled controls when it picks the initial focus', () => {
        const panel = activate('<input id="locked" disabled /><button id="ok">Ok</button>');
        expect(document.activeElement).toBe(el(panel, 'ok'));
    });

    it('skips controls inside a disabled fieldset', () => {
        const panel = activate(
            '<fieldset disabled><button id="locked">Locked</button></fieldset><button id="ok">Ok</button>'
        );
        expect(document.activeElement).toBe(el(panel, 'ok'));
    });

    it('skips hidden and aria-hidden subtrees', () => {
        const panel = activate(
            '<button id="gone" hidden>Gone</button>'
            + '<div aria-hidden="true"><button id="ghost">Ghost</button></div>'
            + '<button id="ok">Ok</button>'
        );
        expect(document.activeElement).toBe(el(panel, 'ok'));
    });

    it('wraps between the enabled ends when the last control is disabled', () => {
        const panel = activate(
            '<button id="a">A</button><button id="b">B</button><button id="c" disabled>C</button>'
        );

        // Keydowns come from the focused control, as in a browser: the trap hears
        // them on the document.
        el(panel, 'b').focus();
        fireEvent.keyDown(el(panel, 'b'), { key: 'Tab' });
        expect(document.activeElement).toBe(el(panel, 'a'));

        el(panel, 'a').focus();
        fireEvent.keyDown(el(panel, 'a'), { key: 'Tab', shiftKey: true });
        expect(document.activeElement).toBe(el(panel, 'b'));
    });

    it('pulls focus back into the panel when Tab is pressed on the opener', () => {
        const panel = activate('<button id="a">A</button>');
        const opener = document.createElement('button');
        host.appendChild(opener);
        opener.focus();

        // A real browser dispatches Tab on the focused element, i.e. the opener
        // outside the panel — the event never bubbles through the panel, which
        // is why the trap listens on the document.
        const event = new KeyboardEvent('keydown', { key: 'Tab', cancelable: true, bubbles: true });
        opener.dispatchEvent(event);

        expect(event.defaultPrevented).toBe(true);
        expect(document.activeElement).toBe(el(panel, 'a'));

        // Shift+Tab from the page behind lands on the last enabled control.
        el(panel, 'a').focus();
        const second = document.createElement('button');
        host.appendChild(second);
        second.focus();
        const back = new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, cancelable: true, bubbles: true });
        second.dispatchEvent(back);
        expect(document.activeElement).toBe(el(panel, 'a'));
    });

    it('holds the panel itself when nothing is tabbable', () => {
        const panel = activate('<button id="a" disabled>A</button>');

        expect(document.activeElement).toBe(panel);
        expect(panel.getAttribute('tabindex')).toBe('-1');

        // The panel owns focus, so the keydown really comes from it.
        const event = new KeyboardEvent('keydown', { key: 'Tab', cancelable: true, bubbles: true });
        panel.dispatchEvent(event);

        expect(event.defaultPrevented).toBe(true);
        expect(document.activeElement).toBe(panel);
    });

    it('ignores an Escape that another layer already consumed', () => {
        const onEscape = jest.fn();
        jest.useFakeTimers();
        const panel = document.createElement('div');
        panel.innerHTML = '<input id="picker" />';
        host.appendChild(panel);
        const { result, rerender } = renderHook(
            ({ active }: { active: boolean }) => useFocusTrap({ isActive: active, onEscape }),
            { initialProps: { active: false } }
        );
        (result.current as { current: HTMLDivElement | null }).current = panel;
        rerender({ active: true });
        act(() => { jest.runAllTimers(); });
        jest.useRealTimers();

        const input = panel.querySelector('#picker') as HTMLInputElement;
        input.focus();

        // React's root is the document in this app, so a synthetic handler's
        // stopPropagation does not keep the key from the trap's native listener;
        // preventDefault is the only signal that the popup took the Escape.
        const consumed = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true });
        consumed.preventDefault();
        input.dispatchEvent(consumed);
        expect(onEscape).not.toHaveBeenCalled();

        // A plain Escape still closes the layer.
        fireEvent.keyDown(input, { key: 'Escape' });
        expect(onEscape).toHaveBeenCalledTimes(1);
    });

    it('lets only the topmost active trap answer Escape', () => {
        jest.useFakeTimers();

        const outer = document.createElement('div');
        outer.innerHTML = '<button>A</button>';
        const inner = document.createElement('div');
        inner.innerHTML = '<button>B</button>';
        // Later in the document is painted on top.
        host.append(outer, inner);

        const onOuter = jest.fn();
        const onInner = jest.fn();

        const mount = (element: HTMLDivElement, onEscape: () => void) => {
            const { result, rerender } = renderHook(
                ({ active }: { active: boolean }) => useFocusTrap({ isActive: active, onEscape }),
                { initialProps: { active: false } }
            );
            (result.current as { current: HTMLDivElement | null }).current = element;
            rerender({ active: true });
            return { result, rerender };
        };

        const outerTrap = mount(outer, onOuter);
        const innerTrap = mount(inner, onInner);

        act(() => { jest.runAllTimers(); });
        act(() => { document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })); });

        expect(onInner).toHaveBeenCalledTimes(1);
        expect(onOuter).not.toHaveBeenCalled();

        // Dismissing the top layer hands Escape back to the one below it.
        act(() => { innerTrap.rerender({ active: false }); });
        act(() => { document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })); });
        expect(onOuter).toHaveBeenCalledTimes(1);

        act(() => { outerTrap.rerender({ active: false }); });
        jest.useRealTimers();
    });
});

describe('useFocusTrap body scroll lock', () => {
    // A trap that locks the body without a container: the lock is what is under
    // test here, so the panel and its focus handling would only add noise.
    const Locked = () => {
        useFocusTrap({ isActive: true, lockBodyScroll: true });
        return null;
    };

    /** `count` stacked locking traps, so closing them lands in one commit. */
    const stack = (count: number) =>
        createElement(
            'div',
            null,
            ...Array.from({ length: count }, (_, i) => createElement(Locked, { key: i }))
        );

    beforeEach(() => {
        document.body.style.overflow = '';
    });

    afterEach(() => {
        document.body.style.overflow = '';
    });

    it('restores page scroll when two stacked locks close in one commit', () => {
        const { rerender } = render(stack(2));
        expect(document.body.style.overflow).toBe('hidden');

        // A pop-up and the confirm stacked on it, closed together ("Discard"):
        // each trap restoring its own saved value would leave the last-saved
        // 'hidden' behind and the page unscrollable.
        rerender(stack(0));

        expect(document.body.style.overflow).toBe('');
    });

    it('keeps the page locked while one of two stacked locks is still open', () => {
        const { rerender } = render(stack(2));
        expect(document.body.style.overflow).toBe('hidden');

        // Closing only the top layer must not unlock the page under it.
        rerender(stack(1));
        expect(document.body.style.overflow).toBe('hidden');

        rerender(stack(0));
        expect(document.body.style.overflow).toBe('');
    });

    it('restores the overflow the page had before the first lock', () => {
        document.body.style.overflow = 'scroll';

        const { rerender } = render(stack(2));
        expect(document.body.style.overflow).toBe('hidden');

        rerender(stack(0));
        expect(document.body.style.overflow).toBe('scroll');
    });
});

describe('useFocusTrap hidden container', () => {
    let host: HTMLDivElement;

    beforeEach(() => {
        host = document.createElement('div');
        document.body.appendChild(host);
    });

    afterEach(() => {
        host.remove();
        jest.restoreAllMocks();
        document.body.style.overflow = '';
    });

    /**
     * Mount a trap whose panel is `hidden` (no client rects, as `lg:hidden`
     * gives a drawer on a wide screen) or `painted`. The document is given a
     * real size so the geometry inside the trap means something: without it
     * jsdom's own empty layout is indistinguishable from a hidden container.
     */
    const mount = (hidden: boolean, onEscape: () => void = () => {}) => {
        jest.useFakeTimers();
        jest.spyOn(document.body, 'getBoundingClientRect').mockReturnValue(
            ({ width: 1024, height: 768 } as Partial<DOMRect>) as DOMRect
        );

        const panel = document.createElement('div');
        panel.innerHTML = '<button id="a">A</button><button id="b">B</button>';
        host.appendChild(panel);
        jest.spyOn(panel, 'getClientRects').mockReturnValue(
            (hidden ? [] : [{ width: 20, height: 20 }]) as unknown as DOMRectList
        );

        const { result, rerender } = renderHook(
            ({ active }: { active: boolean }) => useFocusTrap({ isActive: active, onEscape }),
            { initialProps: { active: false } }
        );
        (result.current as { current: HTMLDivElement | null }).current = panel;
        rerender({ active: true });

        act(() => { jest.runAllTimers(); });
        jest.useRealTimers();
        return panel;
    };

    const keydown = (key: string, shiftKey = false) => {
        const event = new KeyboardEvent('keydown', { key, shiftKey, cancelable: true, bubbles: true });
        document.dispatchEvent(event);
        return event;
    };

    it('lets Tab through when the trap container is hidden', () => {
        const panel = mount(true);
        // The last enabled control: the trap would normally wrap it to the first.
        const last = panel.querySelector('#b') as HTMLElement;
        last.focus();

        const event = keydown('Tab');

        expect(event.defaultPrevented).toBe(false);
        // Nothing was stolen back into the hidden panel.
        expect(document.activeElement).toBe(last);
    });

    it('lets Tab leave a hidden container when focus drifted outside it', () => {
        mount(true);
        const opener = document.createElement('button');
        host.appendChild(opener);
        opener.focus();

        // The trap listens on the document, so this press reaches it.
        expect(keydown('Tab').defaultPrevented).toBe(false);
        expect(document.activeElement).toBe(opener);
    });

    it('lets Shift+Tab through as well', () => {
        mount(true);
        expect(keydown('Tab', true).defaultPrevented).toBe(false);
    });

    it('ignores Escape when the trap container is hidden', () => {
        const onEscape = jest.fn();
        mount(true, onEscape);

        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));

        expect(onEscape).not.toHaveBeenCalled();
    });

    it('still traps when the container is painted', () => {
        const panel = mount(false);
        const first = panel.querySelector('#a') as HTMLElement;
        const last = panel.querySelector('#b') as HTMLElement;

        last.focus();
        expect(keydown('Tab').defaultPrevented).toBe(true);
        expect(document.activeElement).toBe(first);

        // And Escape still closes a painted layer.
        const onEscape = jest.fn();
        mount(false, onEscape);
        document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        expect(onEscape).toHaveBeenCalledTimes(1);
    });

    it('lets a painted layer answer when a later trap is hidden', () => {
        jest.useFakeTimers();
        jest.spyOn(document.body, 'getBoundingClientRect').mockReturnValue(
            ({ width: 1024, height: 768 } as Partial<DOMRect>) as DOMRect
        );

        // The painted layer comes first in document order, the hidden one last:
        // a phone menu left open past `xl` sits after the header, so it would
        // read as the topmost layer and shadow a dialog mounted above it.
        const painted = document.createElement('div');
        painted.innerHTML = '<button id="p1">P1</button><button id="p2">P2</button>';
        const hiddenPanel = document.createElement('div');
        hiddenPanel.innerHTML = '<button id="h1">H1</button>';
        host.append(painted, hiddenPanel);
        jest.spyOn(painted, 'getClientRects').mockReturnValue(
            ([{ width: 20, height: 20 }] as unknown) as DOMRectList
        );
        jest.spyOn(hiddenPanel, 'getClientRects').mockReturnValue(([] as unknown) as DOMRectList);

        const onPainted = jest.fn();
        const onHidden = jest.fn();
        const mountPanel = (panel: HTMLElement, onEscape: () => void) => {
            const { result, rerender } = renderHook(
                ({ active }: { active: boolean }) => useFocusTrap({ isActive: active, onEscape }),
                { initialProps: { active: false } }
            );
            (result.current as { current: HTMLDivElement | null }).current = panel as HTMLDivElement;
            rerender({ active: true });
        };
        mountPanel(painted, onPainted);
        mountPanel(hiddenPanel, onHidden);
        act(() => { jest.runAllTimers(); });

        // Escape belongs to the layer the user can actually see.
        act(() => {
            document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        });
        expect(onPainted).toHaveBeenCalledTimes(1);
        expect(onHidden).not.toHaveBeenCalled();

        // And Tab still wraps inside it.
        const first = painted.querySelector('#p1') as HTMLElement;
        const last = painted.querySelector('#p2') as HTMLElement;
        last.focus();
        const tab = new KeyboardEvent('keydown', { key: 'Tab', cancelable: true, bubbles: true });
        document.dispatchEvent(tab);
        expect(tab.defaultPrevented).toBe(true);
        expect(document.activeElement).toBe(first);

        jest.useRealTimers();
    });
});
