import { render, screen } from '@testing-library/react';
import { Switch } from '@/components/ui/Switch';

describe('Switch', () => {
    it('keeps the 20x36 track and grows the phone hit area to 40px', () => {
        render(<Switch aria-label="Feature" />);
        const control = screen.getByRole('switch', { name: 'Feature' });

        // The visual track is unchanged at every width.
        expect(control.className).toContain('h-5');
        expect(control.className).toContain('w-9');

        // Phones only: a pseudo-element pads the hit area out to 40x40
        // (20 + 2*10 tall, 36 + 2*2 wide) without touching layout.
        expect(control.className).toContain('max-sm:before:absolute');
        expect(control.className).toContain('max-sm:before:-inset-y-2.5');
        expect(control.className).toContain('max-sm:before:-inset-x-0.5');
        expect(control.className).toContain('max-sm:before:content-[""]');
    });

    it('does not grow the control itself on phones', () => {
        render(<Switch aria-label="Feature" />);
        const control = screen.getByRole('switch', { name: 'Feature' });

        expect(control.className).not.toContain('max-sm:h-10');
        expect(control.className).not.toContain('max-sm:w-10');
    });
});
