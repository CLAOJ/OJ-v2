import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Select } from '@/components/ui/Select';

const options = <><option value="">All</option><option value="a">A</option></>;

it('is a select of the browser, with what it is given', async () => {
    const change = jest.fn();
    render(<Select aria-label="Kind" defaultValue="" className="w-40" onChange={e => change(e.target.value)}>{options}</Select>);
    const box = screen.getByRole('combobox', { name: 'Kind' });
    expect(box).toHaveClass('select', 'w-40');
    expect(box).not.toHaveClass('w-full');
    await userEvent.selectOptions(box, 'a');
    expect(change).toHaveBeenCalledWith('a');
});

it('says why it stays shut', () => {
    render(<Select aria-label="Kind" value="a" busy="Loading" onChange={() => {}}>{options}</Select>);
    const box = screen.getByRole('combobox');
    expect(box).toBeDisabled();
    expect(box).toHaveDisplayValue('Loading');
    expect(screen.queryByRole('option', { name: 'A' })).toBeNull();
});
