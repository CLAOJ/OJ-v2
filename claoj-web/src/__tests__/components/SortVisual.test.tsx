import { act, fireEvent, render, screen } from '@testing-library/react';
import SortVisual from '@/components/lessons/SortVisual';

const button = (name: string) => screen.getByRole('button', { name });
const slider = () => screen.getByRole('slider') as HTMLInputElement;
const show = () => render(<SortVisual sort="bubble" values={[3, 1, 2]} />);

afterEach(() => jest.useRealTimers());

it('steps forward and back, and stops at both ends', () => {
    show();
    expect(screen.getByText('Dãy ban đầu.')).toBeInTheDocument();
    expect(button('visual.previous')).toBeDisabled();
    fireEvent.click(button('visual.next'));
    expect(screen.getByText('3 lớn hơn 1: sai thứ tự, cần đổi chỗ.')).toBeInTheDocument();
    fireEvent.click(button('visual.previous'));
    expect(screen.getByText('Dãy ban đầu.')).toBeInTheDocument();
    fireEvent.change(slider(), { target: { value: slider().max } });
    expect(screen.getByText('Xong: cả dãy đã đúng thứ tự.')).toBeInTheDocument();
    expect(button('visual.next')).toBeDisabled();
});

it('plays to the end, then plays again from the start', () => {
    jest.useFakeTimers();
    show();
    fireEvent.click(button('visual.play'));
    expect(button('visual.pause')).toBeInTheDocument();
    for (let i = 0; i < 30; i++) act(() => { jest.advanceTimersByTime(1000); });
    expect(slider().value).toBe(slider().max);
    fireEvent.click(button('visual.play'));
    expect(slider().value).toBe('0');
});

it('stops playing when the reader takes a step', () => {
    jest.useFakeTimers();
    show();
    fireEvent.click(button('visual.play'));
    fireEvent.click(button('visual.next'));
    act(() => { jest.advanceTimersByTime(5000); });
    expect(slider().value).toBe('1');
});

it('takes the reader\'s own numbers and refuses bad ones', () => {
    show();
    const input = screen.getByRole('textbox');
    fireEvent.click(button('visual.next'));
    fireEvent.change(input, { target: { value: '7 x' } });
    fireEvent.click(button('visual.apply'));
    expect(screen.getByRole('alert')).toHaveTextContent('visual.invalid');
    expect(input).toHaveAttribute('aria-invalid', 'true');
    expect(slider().value).toBe('1');

    fireEvent.change(input, { target: { value: '9, 8' } });
    fireEvent.click(button('visual.apply'));
    expect(screen.queryByRole('alert')).toBeNull();
    expect(slider().value).toBe('0');
    expect(screen.getByTestId('bars')).toHaveTextContent('98');
});
