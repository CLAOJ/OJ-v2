import { fireEvent, render, screen } from '@testing-library/react';
import { Dialog, DialogContent } from '@/components/ui/Dialog';
import { Select } from '@/components/ui/Select';

// Chrome sends the key to the entry of an open list, inside the box.
it('keeps the dialog when Escape shuts the list of a select box', () => {
    const change = jest.fn();
    render(<Dialog open onOpenChange={change}><DialogContent><Select aria-label="Kind"><option>A</option></Select></DialogContent></Dialog>);
    const box = screen.getByRole('combobox');
    let listOpen = true;
    box.matches = selector => selector === ':open' && listOpen;
    fireEvent.keyDown(screen.getByRole('option'), { key: 'Escape' });
    expect(change).not.toHaveBeenCalled();
    listOpen = false;
    fireEvent.keyDown(box, { key: 'Escape' });
    expect(change).toHaveBeenCalledWith(false);
});
