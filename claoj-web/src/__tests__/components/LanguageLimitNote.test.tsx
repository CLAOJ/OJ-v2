import { render, screen } from '@testing-library/react';
import { LanguageLimitNote } from '@/components/problems/LanguageLimitNote';

const limit = (language: string) => ({ time_limit: 2.5, memory_limit: 64000, language });
const show = (key: string, limits?: ReturnType<typeof limit>[]) => {
    render(<LanguageLimitNote limits={limits} language={{ key, name: key }} />);
    return screen.getByRole('status', { hidden: true });
};

it('shows the limits of the chosen language and that they are its own', () => {
    const note = show('PY3', [limit('CPP17'), limit('PY3')]);
    expect(note).toHaveTextContent('values');
    expect(note).toHaveTextContent('only');
});

it('leaves that remark out for C++', () => {
    const note = show('CPP17', [limit('CPP17')]);
    expect(note).toHaveTextContent('values');
    expect(note).not.toHaveTextContent('only');
});

it('shows nothing for a language without limits of its own, or from an older server', () => {
    expect(show('JAVA', [limit('PY3')])).toBeEmptyDOMElement();
});
it('shows nothing when the server does not say', () => {
    expect(show('JAVA')).toBeEmptyDOMElement();
});
