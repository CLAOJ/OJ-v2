# Lịch theme theo chủ đề

Ngày 28/12/2026. Trạng thái: chờ duyệt.

## Mục tiêu

Admin đặt trước ngày bật của các theme có sẵn (Noel, Tết) trên một trang riêng. Site tự bật và tự tắt theo lịch. Khi cần, admin chọn tay một giao diện và bỏ qua lịch.

Hiện nay theme được bật bằng cách gõ `noel` hoặc `tet` vào dòng `site_theme` trong Misc Configs, và không có ngày bắt đầu hay kết thúc.

Dark/light vẫn do từng người dùng chọn, không thay đổi.

**Không làm trong đợt này**

- Không tạo hay sửa màu, hình của theme trong admin. Theme mới vẫn thêm bằng code.
- Không tính âm lịch. Lịch hằng năm lặp theo ngày dương, nên Tết phải nhập ngày cho từng năm.
- Không đặt giờ, chỉ đặt ngày.

**Không được xảy ra**

- Site đổi giao diện ngay khi deploy mà admin chưa làm gì.
- Lỗi đọc cấu hình làm trang không tải được. Khi có lỗi thì dùng giao diện mặc định.

## Các cách đã xét

1. **Một danh sách lịch, lưu JSON trong `judge_miscconfig`, kèm chọn tay (đã chọn).** Một theme có nhiều lịch, đặt trước được vài năm. Không cần bảng mới, giống cách Name Styles đang lưu.
2. **Mỗi theme đúng một khoảng ngày.** Gọn hơn, nhưng mỗi năm phải sửa lại và không đặt trước được hai đợt cho cùng một theme.
3. **Bảng riêng cho lịch.** Hợp với hàng trăm lịch. Với vài dòng mỗi năm thì chỉ thêm code.

## Trang admin

Trang mới `/admin/site-theme`, nằm cạnh Name Styles trong nhóm Hệ thống.

```
(•) Theo lịch
( ) Giao diện [Mặc định ▾]        Mặc định / Noel / Tết

Đang chạy: Noel (theo lịch, đến hết 31/12/2026)

Theme      Từ ngày      Đến ngày     Hằng năm
[Noel ▾]   20/12/2026   31/12/2026   [x]        Đang chạy   ✕
[Tết  ▾]   30/01/2027   14/02/2027   [ ]        Sắp tới     ✕
[+ Thêm lịch]                               [Lưu]
```

- Ô chọn giao diện chỉ bật khi chọn dòng thứ hai.
- Khi chọn tay, lịch vẫn hiện và vẫn sửa được. Trang cảnh báo rằng lịch đang không chạy, và nêu lịch đang hoặc sắp tới gần nhất nếu có.
- Chọn tay giữ đến khi admin đổi lại, không tự hết hạn.
- Lịch một lần đã qua được giữ lại với nhãn "Đã qua" cho đến khi admin xóa. Lịch hằng năm không có nhãn này, hết đợt thì về "Sắp tới".
- Tích "Hằng năm" cho Tết thì trang nhắc rằng Tết đổi ngày dương mỗi năm. Vẫn cho lưu.
- Nút Lưu ghi cả chế độ và danh sách lịch trong một lần.
- **Xem trước (thêm ngày 28/12/2026):** mỗi theme có một thẻ gồm thanh điều hướng thu nhỏ với logo đã trang trí, một nút bấm, một chữ điểm nhấn và các hình sẽ rơi. Thẻ theo dark/light của người đang xem. Theme đang chạy có nhãn "Đang hiện". Màu của thẻ không bị theme đang chạy trên site làm lẫn.

## Quy tắc

- Ngày tính theo giờ Việt Nam, từ 0h ngày đầu đến hết ngày cuối. Một ngày thì ngày đầu bằng ngày cuối.
- Lịch hằng năm chạy từ đợt đã nhập, rồi lặp lại đúng ngày và tháng đó mỗi năm. Khoảng vắt qua năm mới (20/12 đến 05/01) vẫn chạy đúng. Khoảng này phải ngắn hơn một năm.
- Ngày 29/02 của lịch hằng năm chỉ có ở năm nhuận. Năm thường thì bỏ qua ngày đó, các ngày còn lại trong khoảng vẫn chạy.
- Server từ chối khi: theme lạ, ngày sai định dạng, ngày cuối trước ngày đầu, khoảng hằng năm dài từ một năm trở lên, hoặc hai lịch có chung ít nhất một ngày (tính cả các năm sau của lịch hằng năm). Thông báo nêu rõ dòng bị lỗi.
- Ở chế độ theo lịch, ngày không có lịch nào thì dùng giao diện mặc định.
- Thay đổi hiện ra trong khoảng 1 phút, ở lần tải trang kế tiếp. Tab đang mở giữ giao diện cũ đến khi tải lại.

## Dữ liệu và API

Vẫn dùng dòng `site_theme`. Giá trị mới là JSON:

```json
{"mode": "schedule", "theme": "default",
 "schedule": [{"theme": "noel", "start": "2026-12-20", "end": "2026-12-31", "yearly": true}]}
```

`mode` là `schedule` hoặc `manual`. `theme` chỉ có tác dụng khi `mode` là `manual`.

**Giá trị cũ:** chữ `noel` hoặc `tet` được đọc như đang chọn tay theme đó, nên deploy không làm site đổi giao diện. Không có dòng này, hoặc giá trị không đọc được, thì coi là theo lịch với danh sách rỗng.

| API | Quyền | Việc |
|---|---|---|
| `GET /api/site-theme` | Công khai | Giữ nguyên dạng trả về `{"theme": ...}`. Server tự tính theme của hôm nay |
| `GET /api/admin/site-theme` | Xem hoặc sửa Misc Configs | Trả về cấu hình và theme đang chạy |
| `PUT /api/admin/site-theme` | Sửa Misc Configs | Kiểm tra rồi lưu |

Phần web hiển thị theme (màu, logo, hiệu ứng rơi, bộ nhớ đệm 1 phút) giữ nguyên với người xem. CSS chỉ thêm bộ chọn cho thẻ xem trước.

## Các chỗ cần sửa

- API: `claoj/api/v2/site_theme.go` và `claoj/api/router.go`.
- Web: trang mới, menu trong `AdminShell.tsx`, `lib/adminApi.ts`, chuỗi tiếng Việt và tiếng Anh.
- Câu hướng dẫn trong trang Misc Configs đang bảo gõ `noel`, `tet`: đổi thành chỉ sang trang mới.
- `docs/openapi/openapi.yaml`.

## Kiểm thử

- Go: đúng ngày đầu, đúng ngày cuối, trước và sau một ngày; mốc 0h giờ Việt Nam khi server chạy UTC; lịch một ngày; lịch hằng năm ở năm đầu, năm sau, trước đợt đầu tiên, khi vắt qua năm mới và khi có ngày 29/02; lịch một lần trùng với đợt năm sau của lịch hằng năm; chọn tay đè lên lịch; giá trị cũ `noel`; JSON hỏng; từng trường hợp bị từ chối khi lưu; quyền truy cập.
- Web: chọn tay thì hiện cảnh báo, thêm và xóa lịch, tích "Hằng năm", lưu gửi đúng dữ liệu.

## Để người làm tự quyết

Cách chia hàm, câu chữ cụ thể trên giao diện, và biểu tượng trong menu.

## Ghép với PR 2 (28/12/2026)

Giao diện của 11 dịp, hình ảnh và nút cho người xem tự chọn lấy từ PR 2 (`specs/002-occasion-themes/`). Trang admin và cách lưu lịch theo tài liệu này, thêm:

- Lịch hằng năm của Tết theo âm lịch: giữ nguyên số ngày trước và sau mùng 1. Lịch phải có mùng 1 Tết và không quá 30 ngày trước hoặc sau. Bảng ngày Tết có đến năm 2040.
- Tết và Lễ Tình nhân được phép trùng ngày, khi đó giao diện Tết hiện. Các theme khác vẫn không được trùng.
- Mỗi thẻ xem trước có nút "Đặt lịch", thêm một dòng hằng năm với ngày thường dùng của dịp đó.
