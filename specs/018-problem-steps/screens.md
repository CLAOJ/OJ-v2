# Screens: Making a Problem Step by Step

Layout to approve with [spec.md](./spec.md). Words are final drafts in Vietnamese; English follows them.

## Start of creating

```text
Tạo bài tập
┌───────────────────────────────┐ ┌───────────────────────────────┐
│ Soạn từ đầu                   │ │ Nhập từ Polygon               │
│ Viết đề, rồi thêm test và     │ │ Lấy đề, test, checker và code │
│ code mẫu.                     │ │ mẫu từ gói .zip có sẵn.       │
└───────────────────────────────┘ └───────────────────────────────┘
```

## The frame (every part, creating and editing)

```text
← Tổng hai số  (tong_hai_so)   [Đang ẩn]                 Xem bài   Thêm ▾
┌─────────────┬──────────────────┬───────────┬────────────┬─────────────────┐
│ 1 Đề bài    │ 2 Phân loại &    │ 3 Test    │ 4 Code mẫu │ 5 Kiểm tra &    │
│ Xong        │   giới hạn · Xong│ Thiếu test│ Chưa có    │   công khai     │
└─────────────┴──────────────────┴───────────┴────────────┴─────────────────┘
! Bài chưa có test nên chưa nộp được.                          Thêm test →
  (one strip: first a blocker, else the sample code, else nothing)

  Test
  Dữ liệu để chấm bài nộp. Mỗi test gồm một tệp vào và một tệp ra.
  ...content, at most 7 fields before unfolding...

─────────────────────────────────────────────────────────────────────────────
Có thay đổi chưa lưu                        Hoàn tác   [Lưu]   [Lưu và tiếp tục]
```

- "Thêm ▾": clarifications, editorial, translations, compare submissions, copy. Seven buttons today.
- "Lưu và tiếp tục" only while the problem is unfinished.
- Phone: the bar becomes "3/5 Test · Thiếu test ▾", the save bar stays at the bottom edge.

## What is in each part

| Part | Question it answers | In view | Folded |
|---|---|---|---|
| 1 Đề bài | What does the solver read? | name, code, statement or PDF with its examples | summary and picture for sharing |
| 2 Phân loại & giới hạn | How hard is it, and what is it judged with? | **Phân loại**: group, types, points. **Giới hạn**: time, memory, partial scoring, languages | table of languages with own limits; source, authors and licence |
| 3 Test | What is it judged on? | upload box, list of tests, checker | files, interactor and graders, tests managed by hand |
| 4 Code mẫu | Is it right? | language, code, "Lưu và chấm", result per test | check codes, table of all runs |
| 5 Kiểm tra & công khai | Who may see it, and is it ready? | findings, who sees it, button | date; organizations and banned users; curators and testers; who sees sources and tests |

Every field of today's form and test data page has its place here. Roles see only the fields they have today.

## Part 2

Two cards, side by side on a computer, one above the other on a phone.

```text
Phân loại                                Giới hạn
Nhóm   [ Cơ bản ▾ ]                      Thời gian [ 1   ] giây   Bộ nhớ [ 256 ] MB
Dạng   [ Số học × ] [ + Thêm ]           [x] Chấm điểm từng phần
Điểm của bài  [ 2   ]
 1-2 Nhập môn, cơ bản                    Ngôn ngữ và giới hạn riêng
 2-3 Nâng cao, đề tỉnh, khu vực          Cho phép 6/6 · giới hạn riêng: Python 3     ▾
 3-5 Đề quốc gia, chủ đề hiếm, kết hợp
 (khác với điểm subtask ở phần Test)

Ngôn ngữ và giới hạn riêng, unfolded                         Chọn tất cả
  Cho phép   Ngôn ngữ      Thời gian (giây)   Bộ nhớ (MB)
  [x]        C++17         [ 1    ] grey      [ 256 ] grey
  [x]        Python 3      [ 2.5  ]           [ 512 ]       Dùng giới hạn chung
  [ ]        Pascal        (not allowed: boxes closed)
Để trống là dùng giới hạn chung.
```

On a phone each language is a row with its tick and name; its two boxes stand below it. With more than ten
languages there is a box to search.

## Sample code with check codes

```text
Code mẫu      C++17 ▾                                        [Lưu và chấm]
┌───────────────────────────────────────────────────────────────────────┐
│ editor                                                                │
└───────────────────────────────────────────────────────────────────────┘
Đạt 20/20 test · chậm nhất 0,31 s ở test 14 · giới hạn 1 s

Code kiểm chứng (không bắt buộc)                 + Thêm   [Chạy tất cả]
Thử xem test có bắt được lời giải sai hoặc chậm không.
  Tên            Mong đợi     Kết quả              Chậm nhất
  Code mẫu       Đạt          Đạt                  0,31 s
  Duyệt O(n²)    Quá chậm     Đạt            !     0,84 s
  Quên số âm     Sai kết quả  Sai ở test 7         0,30 s
! "Duyệt O(n²)" vẫn đạt: thêm test lớn hơn hoặc giảm giới hạn thời gian.
```

## Check and publish

```text
Phải sửa (0)
Nên xem lại (2)
  ! Ví dụ 2 trong đề chưa có trong test              Thêm ví dụ vào test
  ! Test 4 và test 9 có dữ liệu vào giống nhau        Mở test
Đã kiểm tra: đề bài, ngôn ngữ, 20 test, code mẫu, giới hạn, điểm.

Sau khi công khai: mọi người đều thấy bài này.                 [Công khai]
```
