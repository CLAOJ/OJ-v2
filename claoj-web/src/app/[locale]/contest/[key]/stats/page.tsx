'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { useParams } from 'next/navigation';

interface ProblemStats {
  problem_code: string;
  problem_name: string;
  problem_label: string;
  total: number;
  accepted: number;
  ac_rate: string;
}

interface LanguageStats {
  language: string;
  count: number;
}

interface ScoreDistribution {
  score_range: string;
  count: number;
}

interface ContestPublicStats {
  contest_key: string;
  contest_name: string;
  total_participants: number;
  total_submissions: number;
  problems: ProblemStats[];
  languages: LanguageStats[];
  score_distribution: ScoreDistribution[];
  scoreboard_hidden?: boolean;
}

export default function ContestStatsPage() {
  const t = useTranslations();
  const params = useParams();
  const key = params.key as string;

  const [stats, setStats] = useState<ContestPublicStats | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function fetchStats() {
      try {
        const response = await api.get(`/contest/${key}/stats/public`);
        setStats(response.data);
      } catch (error) {
        // Failed to fetch contest stats - will show error state
      } finally {
        setLoading(false);
      }
    }

    fetchStats();
  }, [key]);

  if (loading) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="flex items-center justify-center h-64">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
        </div>
      </div>
    );
  }

  if (!stats) {
    return (
      <div className="container mx-auto px-4 py-8">
        <div className="text-center text-destructive">
          <h1 className="text-2xl font-bold mb-2">{t('Contest.notFound')}</h1>
          <p>{t('Contest.notFoundDesc')}</p>
        </div>
      </div>
    );
  }

  if (stats.scoreboard_hidden) {
    return (
      <div className="container mx-auto px-4 py-8">
        <h1 className="text-3xl font-bold mb-2">{stats.contest_name}</h1>
        <p className="p-12 text-center text-sm text-muted-foreground">{t('Contest.scoreboardHidden')}</p>
      </div>
    );
  }

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="mb-8">
        <h1 className="text-3xl font-bold mb-2">{stats.contest_name}</h1>
        <p className="text-muted-foreground">
          {t('stats.title')}
        </p>
      </div>

      {/* Overview Cards */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
        <StatCard
          label={t('stats.total_participants')}
          value={stats.total_participants.toLocaleString()}
        />
        <StatCard
          label={t('stats.total_submissions')}
          value={stats.total_submissions.toLocaleString()}
        />
        <StatCard
          label={t('stats.total_problems')}
          value={stats.problems.length.toString()}
        />
        <StatCard
          label={t('stats.submissions_per_participant')}
          value={(stats.total_submissions / Math.max(stats.total_participants, 1)).toFixed(1)}
        />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Problem Statistics */}
        <div className="bg-card rounded-lg shadow p-6">
          <h2 className="text-xl font-semibold mb-4">
            {t('stats.problem_statistics')}
          </h2>
          <div className="space-y-3">
            {stats.problems.map((problem) => (
              <div
                key={problem.problem_label}
                className="flex items-center justify-between p-3 bg-muted rounded"
              >
                <div className="flex items-center gap-3">
                  <span className="font-bold text-primary w-8">{problem.problem_label}</span>
                  <div>
                    <div className="font-medium">{problem.problem_name}</div>
                    <div className="text-sm text-muted-foreground">{problem.problem_code}</div>
                  </div>
                </div>
                <div className="text-right">
                  <div className="font-semibold">
                    {problem.accepted} / {problem.total}
                  </div>
                  <div className="text-sm text-muted-foreground">{t('Contest.acPercent', { rate: problem.ac_rate })}</div>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Language Distribution */}
        <div className="bg-card rounded-lg shadow p-6">
          <h2 className="text-xl font-semibold mb-4">
            {t('stats.language_distribution')}
          </h2>
          <div className="space-y-3">
            {stats.languages.map((lang) => (
              <div
                key={lang.language}
                className="flex items-center justify-between p-3 bg-muted rounded"
              >
                <span className="font-medium">{lang.language}</span>
                <div className="flex items-center gap-4">
                  <div className="w-32 bg-foreground/10 rounded-full h-2">
                    <div
                      className="bg-blue-600 h-2 rounded-full"
                      style={{
                        width: `${(lang.count / Math.max(stats.total_submissions, 1)) * 100}%`,
                      }}
                    />
                  </div>
                  <span className="font-semibold w-16 text-right">
                    {lang.count.toLocaleString()}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Score Distribution */}
        <div className="bg-card rounded-lg shadow p-6">
          <h2 className="text-xl font-semibold mb-4">
            {t('stats.score_distribution')}
          </h2>
          <div className="space-y-3">
            {stats.score_distribution.map((dist) => (
              <div
                key={dist.score_range}
                className="flex items-center justify-between p-3 bg-muted rounded"
              >
                <span className="font-medium">{dist.score_range}</span>
                <div className="flex items-center gap-4">
                  <div className="w-32 bg-foreground/10 rounded-full h-2">
                    <div
                      className="bg-green-600 h-2 rounded-full"
                      style={{
                        width: `${(dist.count / Math.max(stats.total_participants, 1)) * 100}%`,
                      }}
                    />
                  </div>
                  <span className="font-semibold w-16 text-right">
                    {dist.count.toLocaleString()}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Top Performers Placeholder */}
        <div className="bg-card rounded-lg shadow p-6">
          <h2 className="text-xl font-semibold mb-4">
            {t('stats.top_performers')}
          </h2>
          <p className="text-muted-foreground text-center py-8">
            {t('stats.view_ranking')}
          </p>
          <a
            href={`/contest/${key}`}
            className="block text-center mt-4 text-primary hover:underline"
          >
            {t('Contest.scoreboard')} →
          </a>
        </div>
      </div>
    </div>
  );
}

function StatCard({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="bg-card rounded-lg shadow p-4 text-center">
      <div className="text-2xl font-bold text-primary mb-1">{value}</div>
      <div className="text-sm text-muted-foreground">{label}</div>
    </div>
  );
}
