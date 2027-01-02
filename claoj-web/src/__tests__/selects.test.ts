import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';

const files = (dir: string): string[] => readdirSync(dir).flatMap(name => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return name === '__tests__' ? [] : files(path);
    return path.endsWith('.tsx') ? [path] : [];
});

it('draws every select box with components/ui/Select', () => {
    const own = files(join(process.cwd(), 'src')).filter(path => /<select\b/.test(readFileSync(path, 'utf8')));
    expect(own.map(path => path.replace(/\\/g, '/').split('/src/')[1])).toEqual(['components/ui/Select.tsx']);
});
