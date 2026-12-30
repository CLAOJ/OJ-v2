import {
    Trophy, Flame, Swords, Languages, Flag, Droplet, Undo2, Medal, Sparkles, Crown,
    Puzzle, Star, Award, Target, Rocket, Zap, Gem, Heart, Clock, Globe, BookOpen,
    Code2, Brain, Compass, Mountain, Sun, Moon, Shield, Gift, ThumbsUp, Bug, ScrollText, Timer,
    type LucideIcon,
} from 'lucide-react';

/** Fixed set admins pick a badge icon from (no uploads). */
export const ACHIEVEMENT_ICONS: Record<string, LucideIcon> = {
    Trophy, Flame, Swords, Languages, Flag, Droplet, Undo2, Medal, Sparkles, Crown,
    Puzzle, Star, Award, Target, Rocket, Zap, Gem, Heart, Clock, Globe, BookOpen,
    Code2, Brain, Compass, Mountain, Sun, Moon, Shield, Gift, ThumbsUp, Bug, ScrollText, Timer,
};

export const ACHIEVEMENT_ICON_NAMES = Object.keys(ACHIEVEMENT_ICONS);

/** The badge's icon, falling back to Award for an unknown name. */
export function achievementIcon(name: string | null | undefined): LucideIcon {
    return ACHIEVEMENT_ICONS[name ?? ''] ?? Award;
}