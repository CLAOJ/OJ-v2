// Names of the tabs that v1 translated. A name that an administrator gives a tab
// comes before these; a label that is in neither is shown as it is.
export const NAV_LANGUAGES = ['vi', 'en'] as const;
export type NavLanguage = (typeof NAV_LANGUAGES)[number];

export const NAV_LABELS: Record<NavLanguage, Record<string, string>> = {
    vi: {
        Home: 'Trang chủ', Problems: 'Bài tập', Submissions: 'Bài nộp', Leaderboard: 'Bảng xếp hạng', Organizations: 'Tổ chức',
        Contests: 'Kỳ thi', About: 'Giới thiệu', Judges: 'Máy chấm', Users: 'Thành viên',
    },
    en: {
        'Trang chủ': 'Home', 'Bài tập': 'Problems', 'Bài nộp': 'Submissions', 'Bảng xếp hạng': 'Leaderboard', 'Tổ chức': 'Organizations',
        'Kỳ thi': 'Contests', 'Giới thiệu': 'About', 'Máy chấm': 'Judges', 'Thành viên': 'Users',
        'Khóa học': 'Course', 'Đề thi': 'Exams', 'Thêm': 'More', 'Trạng thái hệ thống': 'System status', 'Cập nhật': 'Updates',
    },
};

/** What a visitor in this language reads on the tab. */
export function navLabel(item: { label: string; labels?: Record<string, string> | null }, language: string): string {
    return item.labels?.[language] || (NAV_LABELS[language as NavLanguage]?.[item.label] ?? item.label);
}
