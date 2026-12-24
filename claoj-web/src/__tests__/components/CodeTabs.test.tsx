import { fireEvent, render, screen } from '@testing-library/react';
import CodeTabs from '@/components/lessons/CodeTabs';

jest.mock('@/components/common/CodeBlock', () => ({
    __esModule: true,
    default: ({ children }: { children: React.ReactNode }) => <pre>{children}</pre>,
}));

const tab = (name: string) => screen.getByRole('tab', { name });
const code = () => screen.getByRole('tabpanel').textContent;

beforeEach(() => localStorage.clear());
afterEach(() => jest.restoreAllMocks());

it('starts on C++ and moves with the arrow keys', () => {
    render(<CodeTabs cpp="int a;" python="a = 1" />);
    expect(screen.getAllByRole('tab').map((t) => t.textContent)).toEqual(['C++', 'Python']);
    expect(tab('C++')).toHaveAttribute('aria-selected', 'true');
    expect(tab('Python')).toHaveAttribute('tabindex', '-1');
    expect(code()).toBe('int a;');

    fireEvent.keyDown(tab('C++'), { key: 'ArrowRight' });
    expect(tab('Python')).toHaveFocus();
    expect(tab('Python')).toHaveAttribute('aria-selected', 'true');
    expect(code()).toBe('a = 1');

    fireEvent.keyDown(tab('Python'), { key: 'ArrowRight' });
    expect(tab('C++')).toHaveFocus();
    fireEvent.keyDown(tab('C++'), { key: 'ArrowLeft' });
    expect(tab('Python')).toHaveFocus();
});

it('remembers the choice and applies it to every block on the page', () => {
    render(<><CodeTabs cpp="int a;" python="a = 1" /><CodeTabs cpp="int b;" python="b = 2" /></>);
    fireEvent.click(screen.getAllByRole('tab', { name: 'Python' })[0]);
    expect(localStorage.getItem('claoj-lesson-lang')).toBe('python');
    expect(screen.getAllByRole('tabpanel').map((p) => p.textContent)).toEqual(['a = 1', 'b = 2']);
});

it('opens on the remembered language', () => {
    localStorage.setItem('claoj-lesson-lang', 'python');
    render(<CodeTabs cpp="int a;" python="a = 1" />);
    expect(code()).toBe('a = 1');
});

// Last: the choice kept in memory outlives the test.
it('still switches when storage is blocked', () => {
    jest.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('blocked'); });
    jest.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('blocked'); });
    render(<CodeTabs cpp="int a;" python="a = 1" />);
    expect(code()).toBe('int a;');
    fireEvent.click(tab('Python'));
    expect(code()).toBe('a = 1');
});
