import { buildHeatmapWeeks } from '@/lib/heatmap';

const days = [
    { date: '2026-11-29', count: 1 },
    { date: '2026-11-30', count: 0 },
    { date: '2026-12-01', count: 2 },
];

describe('buildHeatmapWeeks frozen days', () => {
    it('flags only the days listed as frozen', () => {
        const cells = buildHeatmapWeeks(days, 5, ['2026-11-30']).flat().filter(Boolean);
        const byDate = Object.fromEntries(cells.map(cell => [cell!.date, cell!.frozen]));
        expect(byDate).toEqual({ '2026-11-29': undefined, '2026-11-30': true, '2026-12-01': undefined });
    });

    it('leaves every cell unflagged when no frozen days are given', () => {
        const cells = buildHeatmapWeeks(days).flat().filter(Boolean);
        expect(cells.every(cell => cell!.frozen === undefined)).toBe(true);
    });
});