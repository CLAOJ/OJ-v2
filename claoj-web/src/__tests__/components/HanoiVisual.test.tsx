import { fireEvent, render, screen } from '@testing-library/react';
import HanoiVisual from '@/components/lessons/HanoiVisual';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';

const toEnd = () => {
    const slider = screen.getByRole('slider') as HTMLInputElement;
    fireEvent.change(slider, { target: { value: slider.max } });
};

it('runs on the reader\'s own number, and keeps the drawing when it is wrong', () => {
    render(<HanoiVisual disks={3} />);
    toEnd();
    expect(screen.getByText('Xong: 3 đĩa đã ở cọc C, sau 7 lần chuyển.')).toBeInTheDocument();
    const box = screen.getByRole('textbox');
    fireEvent.change(box, { target: { value: '9' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    expect(screen.getByRole('alert')).toHaveTextContent('visual.wrongData visual.format.hanoi');
    expect(screen.getByText('Xong: 3 đĩa đã ở cọc C, sau 7 lần chuyển.')).toBeInTheDocument();
    fireEvent.change(box, { target: { value: '4' } });
    fireEvent.click(screen.getByRole('button', { name: 'visual.apply' }));
    expect(screen.getByText('Cần chuyển 4 đĩa từ A sang C.')).toBeInTheDocument();
});

it('names the role of each peg in the call that is running', () => {
    const { container } = render(<HanoiVisual disks={2} />);
    const roles = () => [...container.querySelectorAll('.grid-cols-3 > div')].map((peg) => peg.textContent);
    expect(roles()).toEqual(['A', 'B', 'C']);
    fireEvent.change(screen.getByRole('slider'), { target: { value: '2' } });
    expect(roles()).toEqual(['Atừ', 'Bsang', 'Ccòn lại']);
    fireEvent.change(screen.getByRole('slider'), { target: { value: '5' } });
    expect(roles()).toEqual(['Acòn lại', 'Btừ', 'Csang']);
});

it('has its words in both languages', () => {
    for (const { Learn: { visual } } of [en, vi]) {
        expect(visual.hanoi && visual.format.hanoi).toBeTruthy();
        expect(Object.keys(visual.legend.hanoi)).toEqual(['compare', 'mark', 'done']);
    }
});
