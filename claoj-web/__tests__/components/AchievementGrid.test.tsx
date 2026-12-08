import { render, screen } from '@testing-library/react';
import { AchievementGrid } from '@/components/achievements/AchievementGrid';
import type { AchievementItem } from '@/types';

jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, values?: Record<string, unknown>) =>
        values ? `${key}:${JSON.stringify(values)}` : key,
}));

const solver = (over: Partial<AchievementItem> = {}): AchievementItem => ({
    key: 'solver', name: 'Solver', description: 'Public problems solved', icon: 'Trophy', colour: '#0a7',
    levels: [10, 20, 50, 100, 200, 500, 1000, 2000], level: 6, unlocked_at: '2026-01-01T00:00:00Z',
    value: 585, next_threshold: 1000, rarity: 1.2, rarity_by_level: [], holders: 30, holders_by_level: [],
    hidden: false, ...over,
});

describe('AchievementGrid', () => {
    it('shows the owner their progress to the next level', () => {
        render(<AchievementGrid items={[solver()]} hiddenRemaining={0} isOwner />);
        expect(screen.getByText('progress:{"value":585,"next":1000}')).toBeInTheDocument();
        expect(screen.queryByText(/levelNeeds/)).not.toBeInTheDocument();
    });

    it('shows other viewers what the held level takes, not the owner\'s progress', () => {
        render(<AchievementGrid items={[solver()]} hiddenRemaining={0} isOwner={false} />);
        expect(screen.getByText('levelNeeds:{"level":"VI","n":500}')).toBeInTheDocument();
        expect(screen.queryByText(/progress:/)).not.toBeInTheDocument();
        expect(screen.getByText(/rarity:/)).toBeInTheDocument();
    });

    it('hides badges the user does not have from other viewers, and the hidden count', () => {
        const locked = solver({ key: 'bitmask', name: 'Bitmask', level: 0, unlocked_at: null, value: 2, next_threshold: 5 });
        render(<AchievementGrid items={[solver(), locked]} hiddenRemaining={3} isOwner={false} />);
        expect(screen.getByText('Solver')).toBeInTheDocument();
        expect(screen.queryByText('Bitmask')).not.toBeInTheDocument();
        expect(screen.queryByText(/hiddenRemaining/)).not.toBeInTheDocument();
    });

    it('still shows the owner their locked badges greyed, and the hidden count', () => {
        const locked = solver({ key: 'bitmask', name: 'Bitmask', level: 0, unlocked_at: null, value: 2, next_threshold: 5 });
        render(<AchievementGrid items={[solver(), locked]} hiddenRemaining={3} isOwner />);
        expect(screen.getByText('Bitmask')).toBeInTheDocument();
        expect(screen.getByText('progress:{"value":2,"next":5}')).toBeInTheDocument();
        expect(screen.getByText(/hiddenRemaining/)).toBeInTheDocument();
    });

    it('says nothing is unlocked when another viewer finds only locked badges', () => {
        render(<AchievementGrid items={[solver({ level: 0, unlocked_at: null })]} hiddenRemaining={0} isOwner={false} />);
        expect(screen.getByText('noneUnlocked')).toBeInTheDocument();
    });
});
