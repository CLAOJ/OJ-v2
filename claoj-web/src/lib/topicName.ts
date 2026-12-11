import { useLocale } from 'next-intl';
import englishNames from '@/i18n/problemTypes.en.json';

/**
 * English names of problem topics, keyed by the topic's slug
 * (judge_problemtype.name). Topics live in the database with one,
 * Vietnamese, name; the English site looks them up here and falls back to the
 * database name for a topic added since (add it to problemTypes.en.json).
 * Kept out of en.json because the Vietnamese names must keep coming from the
 * database, and en.json and vi.json have to hold the same keys.
 */
const EN: Record<string, string> = englishNames;

export interface TopicLike {
    slug?: string;
    /** The database (Vietnamese) name. */
    name: string;
}

export function topicName(locale: string, topic: TopicLike): string {
    return (locale === 'en' && topic.slug && EN[topic.slug]) || topic.name;
}

/** topicName for the current site language. */
export function useTopicName(): (topic: TopicLike) => string {
    const locale = useLocale();
    return (topic: TopicLike) => topicName(locale, topic);
}
