# Data model

All tables are v2's and created at the start of the API.

- **notification_subject** `notification_id` PK, `user_id` (auth_user), `kind` varchar(20), `subject_id`, `first_id` and `last_id` (the comments that a merged notification is about); index (`user_id`,`kind`,`subject_id`), index (`kind`,`subject_id`). Kinds: `contest`, `post`, `update`, `comment` (replies to it), `post_comments`, `invitation`, `cancelled`.
- **notification_event** PK (`kind` varchar(24), `subject_id`, `version` varchar(20)); `reached` last `judge_profile.id`, `created_at`, `done_at`, `cleared_at` (old notifications deleted). `version` is the start time for reminders, otherwise empty. The row `baseline` says that the first start is over.
- **contest_notice** `contest_id` PK, `name`, `start_time`, `end_time`, `time_limit`, `cancelled`: what registered people know.
- **contest_score_change** `participation_id` PK, `old_score`, `changed_at`.
- **site_update** `id`, `title_vi`, `title_en`, `text_vi`, `text_en`, `author_id` (judge_profile), `published_at` null, `created_at`, `updated_at`. Published only with all four texts.
- **notification_preference** gains `web_on_rating`, `web_on_rated_contest`, `web_on_official_post`, `web_on_comment_reply`, `web_on_contest_reminder`, `web_on_organization_contest`, `web_on_post_comment`, `web_on_contest_score`, `web_on_invitation_reminder`, `web_on_site_update` (default on) and `web_on_organization_post` (default off).
