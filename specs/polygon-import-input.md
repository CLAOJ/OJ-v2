# Nhập gói Polygon, cấu hình checker và ô chọn: bản nháp cho specify

Trạng thái: **đã duyệt ngày 2027-01-02**, xem "Các lựa chọn đã chốt". Chưa sửa code. Đã thử trên bản chạy thử ở máy, commit `fbadcc68`, với khoảng 40 gói tự dựng.
Gói thật `spiderman` tải từ Polygon cho cùng kết quả như lỗi 1: 50 test, mỗi test `points="2.0"`, không có nhóm.

## Các lựa chọn đã chốt

- 1A, 3A, 5A, 7A, 8A, 9A, 10A, 11A, 13: theo đề nghị.
- 2C, **mặc định là chấm từng phần** (không phải đúng hết mới có điểm như bản nháp đề nghị).
- 4A, nhưng `testlib.h` dùng bản có sẵn trên máy chấm, không chép từ gói. Gói thật nào cũng kèm file này.
- 6: **test được có điểm lẻ**, ví dụ 2.5. Không nhân lên, không làm tròn.
- 12C: không có công cụ sửa bài cũ, ai cần thì nhập lại.
- B: A. C: A, được phép dùng một mẫu ô chọn có sẵn trên mạng; không hợp thì tự làm.
- Việc đổi kiểu cột điểm trên trang thật chạy tự động khi phát hành.
- Tách spec 019 (phần A) và 020 (phần B, C).

Đề nghị tách hai spec:

- **019 polygon-import**: phần A.
- **020 select-and-checker**: phần B và C.

Cả hai dựa trên nhánh của PR 18, vì PR đó sửa cùng các file.

## A. Nhập gói Polygon

### Làm sai kết quả chấm

**1. Mỗi test lẻ thành một subtask** (`claoj/polygon/plan.go`, `units`)
Gói có điểm từng test, không có nhóm: 4 test thành 4 subtask. `spiderman`: 50 test thành 50 subtask, 150 dòng.
Nhóm `each-test` cũng bị như vậy. Điểm vẫn đúng, nhưng danh sách test khó đọc và khó sửa.
Đây là thiết kế cũ (docs/superpowers/specs/2026-12-23-polygon-upload-design.md), không phải lỗi gõ nhầm.
- A (đề nghị): test không có nhóm và nhóm `each-test` thành test thường, mỗi test giữ điểm riêng. Ngoại lệ: nhóm `each-test` phụ thuộc nhóm khác hoặc được nhóm khác phụ thuộc vẫn là subtask, vì judge chỉ biết phụ thuộc giữa các subtask. Trang xem trước nói rõ lý do.
- B: chỉ sửa test không có nhóm.

**2. Gói không có điểm và không có nhóm thành một subtask 100 điểm**
Đúng 2 trong 4 test: 0 điểm, và các test sau test sai đầu tiên không được chạy.
- A: test thường, phải đúng hết mới có điểm.
- B: test thường, chấm điểm từng phần.
- C (đề nghị): test thường, người nhập chọn A hoặc B ở trang xem trước, mặc định là A như cách chấm của Polygon.

**3. Bài có interactor và checker: bài sai vẫn được AC**
Khi nhập, checker bị bỏ. Nếu interactor chỉ ghi lại kết quả để checker xét, mọi bài nộp đều AC. Đã tái hiện: bài in sai được 2/2 điểm.
Ghi chú hiện tại nói CLAOJ chỉ dùng được interactor là sai: judge chạy được checker sau interactor. Đã thử: bài sai WA, bài đúng AC.
- A (đề nghị): dùng cả hai khi checker là C++ testlib.
- B: giữ như cũ, cảnh báo mạnh hơn.

**4. Checker hoặc interactor dùng file `.h` khác: mọi bài nộp báo lỗi hệ thống (IE)**
Chỉ file chính được chép và trang không cảnh báo. Đã thử: chép thêm file `.h` và khai báo cả hai thì chấm đúng.
- A (đề nghị): chép các file `.h` mà chương trình cần. Lưu lại cấu hình ở trang sửa bài không được làm mất các file này.
- B: phát hiện và từ chối ở trang xem trước.

**5. Bài đọc ghi bằng file được đặt thành nhập xuất chuẩn**
Bài nộp đọc `sum.inp` bị lỗi chạy (IR). CLAOJ đã hỗ trợ đọc ghi file, nên ghi chú hiện tại là sai. Đã thử: đặt tên file thì chấm đúng.
- A (đề nghị): tự đặt tên file vào và file ra theo gói.
- B: cho chọn ở trang xem trước.

### Từ chối gói dùng được

**6. Điểm lẻ (2.5; 33.33) bị từ chối**
- A (đề nghị): nhân tất cả với cùng một số để thành số nguyên. Tỉ lệ giữ nguyên nên điểm bài nộp không đổi. Nếu checker tự cho điểm thì vẫn từ chối, vì điểm của checker không được nhân theo.
- B: làm tròn và ghi chú.

**7. Có nhóm nhưng không có điểm bị từ chối**
- A (đề nghị): mỗi nhóm là một subtask, chia đều điểm, có ghi chú.
- B: cho nhập điểm từng nhóm ở trang xem trước.

**8. Bộ test duy nhất không tên là "tests" bị từ chối**
- A (đề nghị): nếu chỉ có một bộ test thì dùng bộ đó.

### Thông tin và thao tác

**9. Giới hạn vượt mức (ví dụ 120 giây) chỉ bị từ chối sau khi bấm tạo**, và không có chỗ sửa.
- A (đề nghị): cho sửa thời gian và bộ nhớ ngay ở trang xem trước.
- B: từ chối ngay khi đọc gói.

**10. Hình trong đề LaTeX không được chép**, chỉ còn chữ `[Picture: pic.png]`.
- A (đề nghị): chép hình vào đề. Hình có định dạng trang không hỗ trợ thì giữ chữ thay thế và nêu tên trong ghi chú.
- B: chỉ nêu tên các hình cần thêm.

**11. Duyệt đề xuất bài có gói Polygon thì mất mọi ghi chú** (đọc code `fromPackage`, chưa thử trực tiếp).
- A (đề nghị): hiện các ghi chú đó cho người duyệt.

**12. Bài đã nhập trước đây vẫn có subtask một test**
- A (đề nghị): nút "Bỏ subtask chỉ có một test" ở phần Test, có hỏi lại, giữ nguyên điểm. Không đổi subtask có phụ thuộc.
- B: script sửa mọi bài một lượt. Phải chạy trên dữ liệu thật.
- C: không sửa, ai cần thì nhập lại.

**13. Lỗi nhỏ, sửa cùng lúc**
- Phần Test ghi "Test (60)" khi bài có 20 test, và đánh số cả dòng mở, đóng subtask.
- Bảng xem trước liệt kê từng test. Gộp thành một dòng, ví dụ "50 test, mỗi test 2 điểm".
- Ghi chú chỉ tới "trang dữ liệu bài tập", nay là phần Test.

### Không làm trong đợt này

- Cập nhật bài đã có bằng gói mới.
- Nhập các lời giải khác ngoài lời giải chính. Hiện trang không báo là chúng bị bỏ.
- Đề chỉ có HTML.
- Checker trả kết quả `_pc`: hiện được 0 điểm.

### Đã thử và đúng

Nhóm `complete-group`, phụ thuộc giữa nhóm, test lẻ lẫn với nhóm, test mẫu 0 điểm (bị bỏ và có ghi chú), xuống dòng Windows,
tên file test 3 chữ số, gói nằm trong một thư mục, tên và đề tiếng Việt, checker tự cho điểm, gói hỏng hoặc không phải zip,
gói thường (standard), trùng mã, 4 lần tạo cùng lúc (chỉ 1 bài được tạo), người không có quyền, gói 21 MB với 100 test (1,8 giây).

## B. Cấu hình checker (`claoj-web/src/components/admin/problem-data/ConfigTab.tsx`)

Hiện nay: loại checker hiện bằng tên kỹ thuật (`rstripped`, `floatsabs`), ngôn ngữ và kiểu checker phải gõ bằng JSON.

- **Loại checker**: ô chọn chia nhóm "So sánh có sẵn", "So sánh số thực", "Chương trình của bạn". Tên dễ hiểu, kèm tên kỹ thuật.
- **Ngôn ngữ checker**: ô chọn, chỉ gồm ngôn ngữ mà máy chủ nhận. File `.py` thì tự là Python.
- **Kiểu checker**: ô chọn testlib (Polygon), mặc định, themis, cms, coci, peg.
- **Tùy chọn khác theo loại**: số chữ số chính xác cho số thực, cách tách dòng hay từ cho `sorted`, công tắc cho `identical`.
- Interactor có cùng ô ngôn ngữ và kiểu.
- Nút lưu chỉ sáng khi có thay đổi.

Lựa chọn cho JSON:
- A (đề nghị): giữ trong mục "Nâng cao" gập lại, luôn khớp với các ô ở trên. Khóa lạ của bài cũ không bị mất.
- B: bỏ hẳn ô JSON. Bài cũ có khóa lạ sẽ không sửa được khóa đó.

## C. Ô chọn trên toàn trang

Hiện nay có khoảng 50 chỗ dùng ô chọn chung `ui/Select` và khoảng 40 chỗ dùng `<select>` riêng với nhiều kiểu khác nhau.
Danh sách xổ ra là của hệ điều hành nên không theo màu trang và không có hiệu ứng.

- A (đề nghị): gom tất cả về `ui/Select`, vẫn là `<select>` của trình duyệt và được vẽ lại bằng CSS mới (`appearance: base-select`): danh sách bo góc, đổ bóng, đánh dấu mục đang chọn, hiệu ứng mở, nền tối. Chrome và Edge đã hỗ trợ. Trình duyệt chưa hỗ trợ, như Firefox, có ô chọn mới nhưng danh sách xổ ra vẫn của hệ thống.
- B: dùng thư viện Radix Select. Giống nhau trên mọi trình duyệt. Phải viết lại khoảng 90 chỗ, thêm một thư viện, và điện thoại mất bảng chọn quen thuộc của máy.
- C: như A, riêng danh sách dài (ngôn ngữ, nhóm) có ô tìm kiếm.

Cả ba: cao ít nhất 44 px trên điện thoại, dùng được bằng bàn phím, tắt hiệu ứng khi máy đặt giảm chuyển động.

## Bổ sung ngày 02/01/2027

- Sửa code mẫu (nút Sửa, "Lưu và chấm" hoặc "Lưu"): đã thêm vào spec 020 rồi bỏ ra trong cùng ngày, theo ý người dùng. Phần lưu code mẫu giữ nguyên.
- Đã duyệt 6 điểm chỉnh từ bước analyze và cho code spec 019 trên nhánh `acsfid/polygon-import`, mở pull request, không merge.
- Spec 020 thêm: khi bộ test đổi (đã lưu) thì phải chấm lại code mẫu để kiểm chứng; chưa chấm lại thì trang hiện cảnh báo, kèm nút "Chấm lại" ngay tại chỗ.
- Spec 020 thêm: đề bằng file PDF chọn ngay ở đầu phần Đề bài (1A), viết thêm chữ không bắt buộc (2A), ô URL vào "Nâng cao" (3A). Code kiểm chứng lệch kết quả có cảnh báo riêng (A). Chuyển PDF sang Markdown: đã tìm hiểu, người dùng bỏ.
