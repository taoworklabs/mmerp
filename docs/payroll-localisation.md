# Kiến trúc HRM và Payroll đa quốc gia: rà soát thiết kế

> **Trạng thái: kiến trúc đã duyệt (2026-12-24), đợt 1 đã xong, đang làm đợt 2.** Đợt 1 vào `main` ở #283 (engine, kiểu chính sách, bundle Việt Nam), #285 (lưu trữ) và #286 (cấu hình, hai người duyệt). Đợt 2 mỗi việc một PR; ngày trả lương (N1) là việc đầu tiên. Phần chưa xây là thiết kế, không phải hành vi đang chạy: hành vi nằm ở [products/hrm.md](../products/hrm.md), quy tắc đang áp dụng ở [backend.md](./backend.md#localisation). Phần [A](#a-đánh-giá-hiện-trạng) mô tả code ở commit `75c47cab`, trước PR 1. Tài liệu viết bằng tiếng Việt theo yêu cầu của chủ sản phẩm; định danh và contract giữ tiếng Anh. Khi một phần được xây xong, nội dung của nó chuyển sang các tài liệu trên (tiếng Anh) và bị xóa khỏi đây.

Mục lục: [Tóm tắt](#tóm-tắt) · [A. Hiện trạng](#a-đánh-giá-hiện-trạng) · [B. Kiến trúc đích](#b-kiến-trúc-đích) · [C. Mô hình miền](#c-mô-hình-miền) · [D. Gói localisation](#d-đặc-tả-gói-localisation) · [E. Ví dụ cấu hình](#e-ví-dụ-cấu-hình-và-ux) · [F. Luồng tính](#f-luồng-tính-lương) · [G. So sánh phương án](#g-so-sánh-phương-án) · [H. Lộ trình](#h-lộ-trình) · [I. Quyết định](#i-quyết-định-kiến-trúc) · [J. Quyết định và câu hỏi mở](#j-quyết-định-và-câu-hỏi-mở) · [Nguồn](#nguồn)

## Tóm tắt

### Ranh giới giữa cấu hình và code

> **Code định nghĩa từ vựng. Dữ liệu viết câu bằng từ vựng đó.**

Code giữ những thứ có *nghĩa*: phương pháp tính, trường được hỏi trong điều kiện, thứ tự pha, bất biến, mẫu biểu. Dữ liệu giữ những thứ là *lựa chọn*: quỹ nào tồn tại, dùng phương pháp nào, căn cứ gồm gì, ai tham gia, tỷ lệ bao nhiêu, từ ngày nào.

Một thay đổi thuộc về cấu hình khi đạt cả ba:

1. **Diễn đạt được** bằng cách chọn từ một tập đóng, không phải viết logic.
2. **Kiểm được bằng máy**: hệ thống từ chối được cấu hình vô nghĩa mà không cần người đọc code.
3. **Nhìn thấy được hậu quả** trước khi áp dụng, qua mô phỏng và so sánh.

Trượt một điều thì là code. Theo phép thử này, bậc thuế, quỹ mới, điều kiện tham gia và thứ tự ưu tiên hợp đồng là cấu hình; công thức trợ cấp thôi việc và tờ khai thuế là code.

### Quyết định cốt lõi

| Chủ đề | Quyết định |
| --- | --- |
| Phân chia | Phương pháp tính là code; mọi khoản, quỹ, sắc thuế là dữ liệu có kiểu |
| Mặc định | Policy bundle bất biến, có phiên bản, tách khỏi thay đổi của khách |
| Nâng cấp | So sánh ba chiều theo từng object có danh tính ổn định |
| Cập nhật luật | Duyệt trước, tự áp đúng ngày hiệu lực |
| Ghi đè | Bốn loại thay đổi, mỗi loại có luật riêng; kiểm lại toàn bộ sau khi phân giải |
| Hồi tố | Kỳ đã chốt không đổi; chênh lệch tính lại từ đầu mỗi lần nên không thể trùng |
| Công thức | Chưa có; nếu thêm, nó là một phương pháp nữa và mô hình không đổi |

### Chỗ tôi vẫn phản biện

| Đề xuất | Ý kiến |
| --- | --- |
| Cài giá trị mặc định thành cấu hình **sửa được** trong DB | **Không.** Bản sao sửa được mất nguồn gốc ngay lần sửa đầu, và mỗi lần nâng cấp phải đoán đâu là luật, đâu là ý khách. `hrm.legal_params` đang mắc đúng lỗi này. Cài vào DB thì được, nhưng **bất biến**; tùy chỉnh nằm ở lớp trên |
| Gói cung cấp logic migration và upgrade | **Không cần.** Khi hai lớp tách nhau, nâng cấp là duyệt bundle mới và giải quyết từng xung đột. Không có dữ liệu nào phải biến đổi |
| Công thức hạn chế | **Chưa.** Phương pháp + bảng điều kiện đáp ứng đủ mười một thao tác bạn nêu ([E.3](#e3-mười-một-thao-tác-của-quản-trị-viên-lương)) |
| "Cấu hình cao nhất có thể" | Mỗi mức cấu hình cần editor, kiểm tra, mô phỏng, tài liệu, và chuyển trách nhiệm đúng luật sang người cấu hình. Tối ưu là *mọi thay đổi luật thường gặp*, không phải *mọi thay đổi* |
| Bớt phụ thuộc deploy | Phân biệt hai việc. Phụ thuộc **lập trình viên** giảm mạnh. Phụ thuộc **deploy** chỉ giảm một phần: thay đổi lớn về thuế thường kéo theo mẫu biểu mới (Thông tư 89/2026), và mẫu biểu là code |

### Ba việc không đổi

- Lõi hiện tại (hàm thuần, chụp đầu vào, khóa kỳ, 30 ca mẫu) được tách ra, không viết lại.
- Bản Việt Nam đang có lỗi đúng/sai ([A.3](#a3-lỗ-hổng-đúngsai-của-bản-việt-nam)). Cấu hình linh hoạt không tự sửa chúng.
- Không rule engine tổng quát, không code từ database, không cài plugin lúc chạy, không module payroll riêng, ba tầng chính sách thay vì tám.

## A. Đánh giá hiện trạng

Đường dẫn không có thư mục nằm trong `internal/modules/hrm/`.

### A.1 Điều đang đúng, cần giữ

- `calcPayroll` (`payroll_calc.go:144`) thuần: không DB, không đồng hồ, không context. Đây là hạt nhân của engine.
- Thu thập đầu vào (`readBasis`, `payInputs` trong `payroll_inputs.go`) tách khỏi tính toán.
- Tiền là `bigint`, trung gian là `decimal`, làm tròn qua `platform.Round` và `platform.Allocate`.
- Đầu vào và kết quả từng người lưu thành một JSON mã hóa (`payroll.go:54`), nên đổi hình dạng không cần đổi cột.
- Khóa kỳ (`hrm.payroll_locks`, `hrm.payroll_periods`) và quy tắc "sai kỳ cũ thì điều chỉnh ở kỳ mở" chính là "không âm thầm viết lại lịch sử".
- `accounting` đã chứng minh mẫu gói dữ liệu: `templates/vn-tt133.json`, nhúng vào binary, kiểm khi khởi động.

### A.2 Các giả định gắn với Việt Nam

Loại: **1** khái niệm chung · **2** luật theo jurisdiction · **3** chính sách doanh nghiệp · **4** thỏa thuận hợp đồng · **5** trình bày, dịch. "Gói" ở cột Đích là gói localisation nói chung; phần nào là bundle, phần nào là Go xem [D.1](#d1-gói-go-và-policy-bundle-là-hai-thứ).

| Nơi | Giả định | Loại | Đích |
| --- | --- | --- | --- |
| **Mô hình miền** | | | |
| `payroll_types.go:24` `PayrollAmounts` | Một trường mỗi quỹ: `social_insurance`, `employer_union_fee`… | 2 nằm trong hình dạng của 1 | Danh sách `items` |
| `payroll_calc.go:10` `params` | BHXH, BHYT, BHTN, công đoàn, giảm trừ | 2 | Gói |
| `contract_types.go:19` | `allowance` = đóng BHXH và vào đơn giá tăng ca; `support` = không cả hai | 2 trộn với 4 | Khoản lương + tag xử lý |
| `payroll_calc.go:118` `insured()` | Một căn cứ dùng cho cả bảo hiểm, tăng ca và trợ cấp thôi việc | 2 | Mỗi căn cứ một tag |
| `ContractTerms.Salary` | Lương luôn theo tháng | 4, nhưng đóng cứng | Lõi, khi cần lương giờ |
| `payroll_inputs.go:29`, `rehire.go` | Một người là chuỗi `previous_id`, hồ sơ trước phải nghỉ rồi | 1, thiếu | `hrm.persons` |
| **Schema** | | | |
| `migrations/20261023000000_all_baseline.sql:174` | Cột `social_insurance_no`, `tax_code`, `national_id` | 2 | Bảng định danh, khi có nước thứ hai |
| Như trên, `:338`, `:345` | `legal_params` không có quốc gia; giá trị gốc nằm trong migration, lẫn với giá trị khách sửa | 2 | Policy bundle bất biến + lớp thay đổi |
| Như trên, `:221`, `:227` | Năm nghỉ phép là năm dương lịch | 2 | Giữ; ghi là giới hạn |
| Như trên, `:241` | Mỗi kỳ đúng một bảng lương chốt | 1, quá hẹp | Thêm đợt trả ngoài kỳ |
| `20261028092558_hrm_terminations.sql` | `insured_months`, `pension_eligible` | 2 | Giữ cột; khi có nước thứ hai chuyển sang facts |
| `20261029040528_hrm_pit_authorisations.sql` | Ủy quyền quyết toán | 2 | Bảng của gói VN |
| **Tính toán** | | | |
| `payroll_calc.go:111` | Hệ số 150/200/300%, ban đêm | 2, là mức *sàn* | Gói, pháp nhân được đặt cao hơn |
| `payroll_calc.go:221` | Trần 20 × lương cơ sở, 20 × lương tối thiểu vùng | 2 | `Base` của quỹ |
| `payroll_calc.go:243` | Thu nhập tính thuế = gross − miễn − bảo hiểm − giảm trừ | 2 | Gói |
| `payroll_calc.go:301` `incomeTax` | Biểu lũy tiến | 1 | Primitive của engine |
| `calendar.go:97` | Công chuẩn tối đa 26 | 2 | Gói |
| `calendar.go:17` | Nghỉ thứ Bảy, Chủ nhật | 3 | Giá trị mặc định của gói |
| `accrual.go:27`, `:57` | 12 ngày phép, thêm 1 ngày mỗi 5 năm | 2, là mức *sàn* | Gói + chính sách |
| `termination_allowance.go:26`, `:75`, `:112` | Điều 34, 46, 47; làm tròn nửa năm | 2 | Gói |
| **Kiểm tra dữ liệu** | | | |
| `legal_params.go:19` | Danh sách khóa cố định | 2 | Gói khai báo |
| `types.go:44`, `service.go:53` | Vùng lương I–IV theo *pháp nhân* | 2, sai cấp | Theo đơn vị làm việc |
| `report_pit.go:316` | MST 10 hoặc 13 số | 2 | Gói |
| **Quy trình** | | | |
| `service.go`, trường duyệt `reason` | Mã lý do nghỉ việc theo Điều 34 | 2 | Gói cấp danh mục |
| **API** | | | |
| `payroll_types.go:14` | Kỳ lương là `YYYY-MM` | 1, quá hẹp | Khi có nước cần |
| `PayrollLine`, `PayrollTotal` | Trường theo quỹ | 2 | `items` |
| **UI** | | | |
| `web/src/hrm/pages/LegalParamsPage.tsx:35`, `:136` | Danh sách khóa chép lại ở frontend; biểu thuế nhập bằng **JSON** | 2, 5 | Editor theo kiểu tham số |
| `web/src/hrm/components/PayrollTable.tsx:14`, `web/src/hrm/me/PayslipPage.tsx:51` | Cột và tổng theo quỹ | 5 | Nhóm theo `class` |
| `web/src/shared/i18n/currency.ts` | `homeCurrency = 'VND'` | 5 | Cùng tiền tệ |
| **Báo cáo, in, hạch toán** | | | |
| `report.go:27`, `report_layouts.go`, `report_d02lt.go`, `report_pit.go` | D02-LT, 05/KK, 05/QTT | 2 | Gói |
| `print.go`, `payroll.go:667` | Dòng phiếu lương, cột export | 2 trong 1 | Sinh từ `items` |
| `i18n/en.json:202`, `:226` | Căn cứ Bộ luật Lao động 2019 trong mẫu in | 2 | Gói |
| `internal/shared/posting/types.go:27` | `shared` gọi tên quỹ Việt Nam | 2 | Gói khai báo qua `posting.DeclareKind` |
| **Quyền** | | | |
| `types.go`, `hrm.legal_param.manage` | Chỉ cấp toàn tenant | 1 | Giữ; xem lại khi tenant có hai nước |
| **Cấu hình** | | | |
| `internal/core/setting/service.go`, `defaults` | `vi`, `Asia/Ho_Chi_Minh` | 5 | Giữ làm mặc định |
| **Test** | | | |
| `payroll_samples_test.go` | 30 ca VN chạy qua DB | 2 | Giữ nguyên làm lưới an toàn, thêm test thuần cho gói |

### A.3 Lỗ hổng đúng/sai của bản Việt Nam

Phát hiện khi đối chiếu với luật. Chúng tồn tại dù có làm đa quốc gia hay không. Cột "Độ chắc" nói về *cách hiểu luật*; phần code đã đọc trực tiếp.

| # | Vấn đề | Trong code | Hậu quả | Độ chắc |
| --- | --- | --- | --- | --- |
| V1 (đã sửa ở N1) | Không có ngày trả lương | `hrm.payrolls` chỉ có `period_start`, `period_end`; `report.go:67` xếp quý theo kỳ lương | Lương tháng 3 trả ngày 5/4 bị kê vào quý I | Cao: chính `hrm.md` viết thu nhập ghi nhận khi trả |
| V2 | Trả sau khi nghỉ vẫn tính lũy tiến, đủ giảm trừ | `payroll_calc.go:228`–`244` không xét ngày nghỉ | Xem ví dụ dưới | Vừa: Nghị định 253/2026 Điều 50.2, đọc qua nguồn thứ cấp và hướng dẫn của Thuế Hà Nội [1][2] |
| V3 (phần bảo hiểm đã sửa ở N2) | Mọi hợp đồng đều đóng bảo hiểm và tính lũy tiến | `payroll_calc.go:217` chỉ xét 14 ngày; `contract_types` chỉ có `fixed_term` | Hợp đồng thử việc riêng vẫn bị trừ BHXH [5]; hợp đồng dưới 3 tháng không khấu trừ 10% | Cao |
| V4 | Không có mức sàn căn cứ đóng BHXH | `payroll_calc.go:223` chỉ có `Min` với trần | Người làm bán thời gian đóng thiếu | Cao: Luật 41/2024 Điều 31.1.đ [3] |
| V5 | Làm hai nơi | Không khai được bảo hiểm đóng ở nơi khác; hai hồ sơ song song không biết là một người | Đóng trùng, giảm trừ hai lần | Cao [4] |
| V6 (đã sửa ở N2) | TNLĐ-BNN gộp trong `si_employer` (17,5%) | `legal_params.go:19` | Không tính được cho nơi làm thứ hai, nơi chỉ đóng quỹ này | Cao [4] |
| V7 | Tham số không lưu cùng bảng lương | `payroll.go:217` chỉ lưu hash | Không giải thích hay tính lại được từ dữ liệu đã lưu | Cao |
| V8 | Không có thưởng hay khoản biến đổi | Chỉ có `adjustment`, đòi kỳ gốc đã đóng | Thưởng Tết phải nhập như truy lĩnh | Cao |

**V2 bằng số.** Nhân viên nghỉ 20/10/2026, nhận 12.000.000 đ chịu thuế vào 05/11/2026. Hiện tại: 12.000.000 − 15.500.000 giảm trừ < 0, thuế **0 đ**. Theo cách hiểu trên: vượt ngưỡng 5.000.000 đ/lần, khấu trừ 10% là **1.200.000 đ**. Nghỉ giữa tháng rồi nhận lương cuối tháng là chuyện thường, nên lỗi này chạm vào gần như mọi người nghỉ việc.

## B. Kiến trúc đích

### B.1 Sơ đồ

```mermaid
flowchart TB
  app["internal/app<br/>composition root"]
  subgraph hrm ["module hrm: một schema, một service"]
    svc["hrm.Service<br/>chứng từ, quyền, mã hóa, khóa kỳ,<br/>thu thập đầu vào, lưu kết quả"]
    subgraph loc ["localisation/"]
      vn["vn<br/>schemes, thuế, phép, nghỉ việc,<br/>báo cáo, bundle.json"]
      sg["sg<br/>chỉ trong test"]
    end
    pay["pay: engine thuần<br/>kiểu, phân giải, phương pháp, Extension"]
  end
  posting["shared/posting"]
  core["core: record, approval, setting, audit, printing, dataio"]
  plat["platform: decimal, Round, Allocate"]
  app --> svc
  svc --> vn --> pay --> plat
  svc --> pay
  sg -.-> pay
  svc --> posting --> core --> plat
```

Tất cả vẫn trong module `hrm`. Tách `payroll` thành module riêng không có lợi: hai bên dùng chung nhân viên, kỳ và khóa, và module trong `modules/` không được import nhau.

### B.2 Sở hữu

| Phần | Sở hữu | Không được |
| --- | --- | --- |
| `hrm` | Bảng, transaction, quyền, mã hóa, audit, lưu và duyệt chính sách | Nhắc tên quỹ, sắc thuế, mẫu biểu, điều luật |
| `hrm/pay` | Kiểu `Policy`, trình diễn giải, danh mục phương pháp, kiểm tra chính sách, trace, bất biến | DB, context, đồng hồ, tên quốc gia |
| `hrm/localisation/<cc>` | Bundle gốc, phương pháp và trường điều kiện riêng, kiểm tra riêng, phép/nghỉ việc, báo cáo, adapter | Import `hrm`, `store`, hay gói nước khác |
| Database | Bundle đã cài, lịch sử duyệt, thay đổi của khách, chính sách công ty | Biểu thức, script |

`localisation/*` chỉ được import `pay`, `platform` và kiểu `dataio.Sheet`; lint kiểm điều này. Ngoài `localisation/` không có so sánh mã quốc gia.

### B.3 Bất biến

Không cấu hình nào tắt được các điều sau; chúng nằm trong engine.

1. Cùng `Policy` và `Batch` cho cùng kết quả đến từng đồng. Chính sách là *đầu vào* của hàm thuần, không phải thứ engine tự đọc.
2. `net` = Σ earning − Σ deduction − Σ tax; `cost` = Σ earning + Σ employer.
3. Mỗi con số pháp luật trỏ được về khóa, ngày hiệu lực, bundle hoặc người sửa.
4. Bảng lương `posted` chứa đủ dữ liệu để giải thích mà không đọc bảng cấu hình nào.
5. Chính sách đã duyệt không bao giờ bị sửa; chỉ có bản mới thay.
6. Nghĩa của một phương pháp đã phát hành không đổi. Cách tính mới là **tên mới**; sửa lỗi là tăng `engine_version` ([F.4](#f4-trace-và-ảnh-chụp)).
7. Không thay đổi chính sách nào làm đổi bảng lương đã chốt.
8. Thêm một nước không sửa gói nước khác.
9. Jurisdiction không suy ra từ ngôn ngữ, múi giờ hay tiền tệ.
10. Thiếu dữ liệu hay gặp tình huống chưa hỗ trợ là **lỗi có tên**, không bao giờ là một giá trị thay thế ([B.7](#b7-tình-huống-chưa-hỗ-trợ)).

### B.4 Engine: cần gì, khi nào

| Khả năng | Khi nào | Cách làm |
| --- | --- | --- |
| Số cố định, phần trăm, bậc lũy tiến, trần, sàn, prorate | Đã có, gom lại | Primitive trong `pay` |
| Làm tròn theo dòng/tổng | Đã có | Chỉ áp dụng cho khoản doanh nghiệp trả ở nước có luật làm tròn riêng |
| Trace, kiểm bất biến | **Ngay** | [F.4](#f4-trace-và-ảnh-chụp) |
| Lũy kế theo tháng, quý, năm | **Đã có** ở engine và bảng lương; bundle Việt Nam chưa dùng (N3) | `Rule.Accumulate` và `Case.Before`, xem [products/hrm.md](../products/hrm.md#payments-that-add-up). Không có bảng lũy kế riêng để phải đồng bộ |
| Bảng điều kiện | **Ngay**: VN cần cho bảo hiểm và thuế | [D.3](#d3-policy-có-kiểu) |
| Bảng tra tỷ lệ theo khoảng | Đợt 2; trước đó bằng nhiều dòng điều kiện | Phương pháp `table_rate` |
| Làm tròn theo bước, theo hướng | Nước thứ hai | `Element.Rounding` |
| Tính lại hồi tố | Sau bản VN | Chạy lại từ ảnh chụp, lấy chênh lệch |
| Net sang gross | Khi khách cần | Tìm nhị phân trên hàm thuần, không cần engine khác |
| Thứ tự phụ thuộc trong pha, phát hiện vòng | Cùng khoản lương tự tạo | Từ `Base`, không cần công thức |
| Công thức | Khi có bằng chứng | [ADR-3](#adr-3-không-có-ngôn-ngữ-công-thức) |

### B.5 Jurisdiction

Không có một "quốc gia của nhân viên". Có nhiều **yếu tố nối kết**, và mỗi quỹ hay sắc thuế khai nó theo yếu tố nào:

| Yếu tố | Nguồn dữ liệu | Ví dụ dùng nó |
| --- | --- | --- |
| Nơi đăng ký của người sử dụng lao động | Pháp nhân | BHXH, CPF, Social Security |
| Nơi làm việc | Đơn vị tổ chức, tra ngược lên cây | Vùng lương tối thiểu VN; thuế bang và địa phương Mỹ |
| Cư trú thuế | Fact của nhân viên, có ngày | TNCN cư trú/không cư trú; bang cư trú Mỹ |
| Nơi thu thuế cư trú | Fact | Thuế cư trú Nhật (thành phố) |
| Nơi tham gia an sinh | Fact, kèm lý do miễn | Người được cử đi có giấy chứng nhận |

Mã jurisdiction là đường dẫn: `vn`, `vn.r1`, `us.pa`, `us.pa.philadelphia`. Tra tham số đi từ cụ thể đến chung. **Vùng lương tối thiểu là ca dưới-quốc-gia đầu tiên và đã có thật ở Việt Nam**: một pháp nhân có chi nhánh ở hai vùng hiện chỉ khai được một vùng.

Phạm vi:

- **Bản đầu**: một bảng lương = một pháp nhân = một nước = một tiền tệ; vùng theo đơn vị; cư trú thuế; bảo hiểm đóng nơi khác.
- **Điểm mở**: đổi nơi làm giữa kỳ (đoạn `paySegment` thêm `site`), nhiều nơi làm trong một kỳ.
- **Chưa hỗ trợ, nói rõ**: shadow payroll, chia ngày công theo nước, hiệp định thuế, bù thuế. Người được cử đi có hồ sơ ở pháp nhân trả lương.

### B.6 Phân giải và quản trị ghi đè

#### Thứ tự phân giải

Cho một pháp nhân, một jurisdiction và một ngày:

1. Bundle đã duyệt mới nhất: object ở jurisdiction cụ thể nhất, phiên bản mới nhất không sau ngày đó.
2. `statutory_update` hoặc `bundle_correction` của tenant thay object ở bước 1.
3. `company_policy` của pháp nhân, trong giới hạn của object ở bước 2.
4. `exception` còn hạn của pháp nhân.
5. Điều khoản hợp đồng, trong cùng giới hạn như bước 3.
6. [Kiểm toàn bộ kết quả](#kiểm-sau-khi-phân-giải).

Trong cùng một bước, mỗi object chỉ có một thay đổi có hiệu lực tại một ngày; ràng buộc khóa bảo đảm điều này.

#### Chế độ ghi đè

Sáu loại bạn nêu trộn hai trục: *giá trị nào được phép* và *thủ tục nào khi vượt*. Tách ra thì gọn hơn và kết hợp được:

```go
type Guard struct {
	Mode      Mode   // locked, bounded, configurable
	Min, Max  *Value // bounded only; either may be absent; may refer to a param
	Exception bool   // whether evidence may take a value outside
}
```

| Loại trong đề bài | Biểu diễn | Ví dụ |
| --- | --- | --- |
| `locked` | `locked` | Biểu thuế, tỷ lệ BHXH |
| `minimum` | `bounded`, chỉ `Min` | Hệ số tăng ca ngày thường ≥ 150 % |
| `maximum` | `bounded`, chỉ `Max` | Số tháng được chuyển phép |
| `bounded` | `bounded`, cả hai | — |
| `configurable` | `configurable` | Cách tính phụ cấp |
| `exception_required` | `locked` hoặc `bounded`, `Exception = true` | Tỷ lệ TNLĐ-BNN thấp hơn khi có văn bản chấp thuận |

`Guard` do tác giả bundle đặt cho từng trường; trường không khai là `locked`. Khách không nới được `Guard`. Object do khách tạo là `configurable`.

#### Bốn loại thay đổi

| `kind` | Trả lời câu hỏi | Phạm vi | Chạm được `locked` | Bắt buộc có | Khi có bundle mới |
| --- | --- | --- | --- | --- | --- |
| `statutory_update` | "Luật đã đổi, bundle chưa có" | Cả tenant | Có | Số văn bản, ngày ban hành, ngày hiệu lực | Phải đối chiếu; trùng thì hỏi, không tự khép |
| `bundle_correction` | "Bundle ghi sai luật" | Cả tenant | Có | Trích điều khoản, giá trị sai | Như trên; xuất được file gửi nhà phát hành |
| `company_policy` | "Công ty chọn thế này" | Pháp nhân | **Không** | — | Giữ, nếu còn trong giới hạn |
| `exception` | "Chúng tôi được phép làm khác" | Pháp nhân | Chỉ khi `Exception = true` | Văn bản căn cứ, **ngày hết hạn** | Giữ đến ngày hết hạn, có nhắc trước |

Ba loại trừ `company_policy` cần **người duyệt khác người soạn**, không có tùy chọn tắt; quản trị viên tenant có sẵn quyền duyệt. `company_policy` theo quy trình công ty tự chọn: áp ngay, hoặc qua một người duyệt.

Chọn sai loại để lách không được lợi gì: khai chính sách công ty thành `statutory_update` đòi số văn bản và người thứ hai, và nó nổi lên lại ở mỗi lần nâng cấp vì vẫn khác bản gốc. Hệ thống vẫn không biết luật nói gì; nó làm cho việc khai sai phải có hai người ký tên và luôn nhìn thấy được.

#### Kiểm sau khi phân giải

Từng thay đổi hợp lệ riêng lẻ vẫn có thể ghép thành chính sách sai: khách nâng sàn, luật hạ trần. Vì vậy kiểm trên *kết quả đã phân giải*, tại mọi mốc `effective_from` từ kỳ mở trở đi, cho mọi pháp nhân. Số mốc hữu hạn nên kiểm được hết.

| Lớp | Kiểm gì | Khi vi phạm |
| --- | --- | --- |
| 1. Cấu trúc | Kiểu, trường lạ, bậc tăng dần, có dòng mặc định | Không lưu được |
| 2. Tham chiếu | Mọi tham số, tag, khoản, phương pháp tồn tại tại mọi mốc; không có vòng | Không duyệt được |
| 3. Giới hạn | Giá trị *cuối cùng* nằm trong `Guard`, kể cả từ hợp đồng | Không duyệt được; hợp đồng cũ: cảnh báo và áp mức luật |
| 4. Liên object | Sàn ≤ trần bằng số thật; tổng tỷ lệ người lao động < 100 %; hai object không cùng `replaces` một object | Không duyệt được |
| 5. Hành vi | Chạy `examples` của bundle trên bundle; tính thử bảng lương gần nhất trên chính sách ghép; `net` không âm | Ví dụ sai: không duyệt. Tính thử lạ: cảnh báo |

Lớp 1 chạy khi lưu; lớp 1–5 khi duyệt thay đổi hoặc bundle; lớp 2–4 chạy lại khi tạo bảng lương, vì hợp đồng và đơn vị có thể đã đổi. Lỗi nêu object, trường, ngày, pháp nhân và *nguồn của từng vế*, ví dụ "sàn 5.310.000 (bundle 2027-01) lớn hơn trần 5.000.000 (thay đổi #12)".

### B.7 Tình huống chưa hỗ trợ

Quy tắc: **phát hiện, gọi tên, rồi chặn hoặc cảnh báo; không chọn hộ.** Engine trả lỗi có mã và tên object; `hrm` quyết định chặn hay cảnh báo.

| Tình huống | Phát hiện bằng | Xử lý |
| --- | --- | --- |
| Hai phiên bản của một object trong cùng kỳ lương | So phiên bản có hiệu lực ở ngày đầu và ngày cuối kỳ | **Chặn** (`policy_changes_within_period`), nêu object và ngày. Qua được khi bundle khai quy tắc của luật cho object đó, ví dụ "lấy mức cuối kỳ" |
| Nhân viên thuộc hai jurisdiction trong một kỳ | `work_history` và `unit_jurisdictions` cho hai mã khác nhau | **Chặn** dòng lương đó khi có chính sách khác nhau giữa hai nơi; không khác thì không có gì để chọn |
| Jurisdiction bundle không biết | Mã không xuất hiện trong bundle | **Chặn** (`jurisdiction_unknown`). Không lùi về mức quốc gia: gõ nhầm sẽ mất thuế địa phương mà không ai biết |
| Object cần cho kỳ nhưng chưa có phiên bản nào | Tham chiếu không phân giải được | **Chặn** (`param_missing`), như `legal_param_missing` hôm nay |
| Thiếu dữ kiện mà điều kiện cần (tuổi, cư trú thuế) | Điều kiện hỏi trường không có giá trị | **Chặn** (`fact_missing`), nêu người và trường. Không coi là 0 |
| Bundle dùng phương pháp, trường binary không có | Kiểm khi cài | **Không cài được**, nêu tên |
| Kỳ vượt `covers_until` | So ngày | Cảnh báo |
| Khả năng `partial` hoặc `unsupported` ([D.10](#d10-ma-trận-khả-năng)) | Metadata của bundle | Cảnh báo một lần khi chọn bundle; không chặn |

**Hôm nay** tham số được chọn theo ngày cuối kỳ, kể cả khi đổi giữa tháng. PR 1 không đổi kết quả nên giữ nguyên ở đường chạy thật; engine đã phát hiện được. PR 2 đưa ngày vào engine, và ca này trở thành lỗi có tên. Mọi số pháp định Việt Nam hiện có đều đổi vào ngày 1, nên không bảng lương nào đang đúng bị chặn.

## C. Mô hình miền

### C.1 Đối chiếu khái niệm

| Khái niệm trong đề bài | Trong mmerp | Quyết định |
| --- | --- | --- |
| Person | Không có; chuỗi `previous_id` | **Thêm** `hrm.persons` |
| Worker, Employment relationship | `hrm.employees`: một hồ sơ = một quan hệ lao động với một pháp nhân | Giữ tên; ghi rõ nghĩa |
| Employment contract, Compensation | `hrm.contracts` + `ContractTerms` | Giữ; dòng tham chiếu khoản lương |
| Legal entity | `iam.org_units`, `kind = company` | Giữ |
| Assignment | `hrm.work_history` | Giữ |
| Payroll calendar, Pay period | `hrm.payroll_periods` | Giữ; thêm tần suất khi cần |
| Payroll run, result | `hrm.payrolls`, `hrm.payroll_lines` | Giữ; thêm ngày trả, loại, ảnh chụp |
| Earning, Deduction, Employer contribution | Trường của `PayrollAmounts` | **Thay** bằng `items` có `class` |
| Adjustment | `hrm.payroll_adjustments` | Giữ; gắn khoản lương |
| Reversal | Hủy chứng từ + `posting.Void` | Giữ |
| Payment, Settlement | Không có | Chưa thêm; đã chừa chỗ ở [F.5](#f5-sửa-sai-và-hồi-tố) |
| Audit history | `audit.log` | Giữ |

### C.2 Thay đổi đề xuất

```mermaid
erDiagram
  persons ||--o{ employees : "nhiều quan hệ lao động"
  employees ||--o{ contracts : ""
  employees ||--o{ employee_facts : "có ngày"
  contract_types ||--o{ contracts : ""
  policy_bundles ||--o{ policy_reviews : ""
  employees ||--o{ adjustment_proposals : ""
  pay_components ||--o{ contracts : "dòng trong terms"
  payrolls ||--o{ payroll_lines : ""
  payrolls ||--o{ payroll_inputs : ""
  pay_components ||--o{ payroll_inputs : ""
  org_units ||--o{ unit_jurisdictions : ""
```

**Bảng có sẵn, thay đổi**

| Bảng | Thay đổi |
| --- | --- |
| `hrm.employees` | `+ person_id NOT NULL`. Migration tạo một person cho mỗi chuỗi `previous_id` |
| `hrm.contract_types` | `+ category` CHECK `employment, probation, service`: nghĩa pháp lý, thay cho việc đoán từ tên |
| `hrm.contracts` | `+ signed_on date`: luật xét hợp đồng *giao kết* đầu tiên, khác ngày hiệu lực. Trống thì dùng `start_date` |
| `posting.lines`, `accounting.rules` | `+ item`: danh tính của khoản hoặc quỹ; xem [D.9](#d9-hạch-toán) |
| `hrm.payroll_adjustments` | `+ item`, `+ proposal_id` |
| `hrm.payrolls` | `+ pay_date date NOT NULL`, `+ kind` CHECK `regular, off_cycle`, `+ policy jsonb` (ảnh chụp, không nhạy cảm; [F.4](#f4-trace-và-ảnh-chụp)) |
| `hrm.legal_params` | Chuyển sang lớp chính sách theo [bằng chứng nguồn gốc](#kế-thừa-ghi-đè-và-không-rõ-nguồn), rồi bỏ |
| `hrm.payroll_lines.data` | JSON `format` 2: `items` (PR 2), trace (N7); vẫn đọc được dòng không có `format` |

**Bảng mới**

| Bảng | Trường chính | Ghi chú |
| --- | --- | --- |
| `hrm.policy_bundles` | `publisher`, `country`, `revision`, `digest`, `content jsonb`, `installed_at` | **PR 2.** Chỉ thêm. Khóa `(country, digest)`. Ghi khi một bảng lương dùng nó lần đầu. Nguồn và người cài thêm ở C3 |
| `hrm.policy_reviews` | `bundle_id`, `decision` CHECK `approved, deferred`, `until`, `decided_at`, `decided_by`, `reason` | **PR 3.** Chỉ thêm; bundle `approved` mới nhất đang dùng |
| `hrm.policy_changes` | `object_id`, `jurisdiction`, `effective_from`, `content jsonb`, `origin` CHECK `user, legacy_unknown`, người sửa | **PR 2.** Giá trị tham số của khách. PR 3 thêm `kind`, căn cứ, người soạn và người duyệt, `status`, `base_digest`, và làm nó bất biến sau khi duyệt; C2 thêm pháp nhân và `effective_to`. Xem [B.6](#b6-phân-giải-và-quản-trị-ghi-đè) |
| `hrm.adjustment_proposals` | `employee_id`, `source_period_id`, `item`, `amount` mã hóa, `cause jsonb`, `entitled_digest`, `recognized_digest`, `status` | [F.5](#f5-sửa-sai-và-hồi-tố) |
| `hrm.persons` | `id` | Chỉ là danh tính. Trường cá nhân ở lại `employees` đến khi trùng lặp gây hại |
| `hrm.pay_components` | `id`, `object_id`, `active` | Chỉ là danh tính để hợp đồng và khoản nhập tham chiếu. Định nghĩa là một `Element` trong lớp chính sách, nên có cùng phiên bản, duyệt, mô phỏng |
| `hrm.payroll_inputs` | `payroll_id`, `employee_id`, `component_id`, `data` mã hóa | Số tiền *hoặc* số lượng nhập theo kỳ: thưởng, doanh số |
| `hrm.employee_facts` | `employee_id`, `key`, `from_date`, `value` mã hóa | Khóa do gói khai báo, có kiểu |
| `hrm.unit_jurisdictions` | `org_unit_id`, `from_date`, `jurisdiction` | Thay setting `hrm.wage_region` |
| `hrm.employee_identifiers` | `employee_id`, `kind`, `value` mã hóa | Loại và mẫu kiểm do policy khai báo. Đợt 4 |

**Vì sao chính sách pháp định là JSON mà không vi phạm "không biến domain thành JSON".** `content` là một tài liệu có kiểu Go, từ chối trường lạ, kiểm toàn bộ khi ghi, bất biến sau khi duyệt, luôn được đọc trọn và không bao giờ bị join hay sửa từng phần. Tách thành mười bảng quan hệ chỉ để ghép lại mỗi lần tính lương thì thêm việc mà không thêm ràng buộc nào. Repo đã làm vậy với luồng duyệt (`approval`, cột `flow` và ảnh chụp `plan`). Ngược lại, danh tính khoản lương, hợp đồng, nhân viên được tham chiếu và lọc, nên là bảng quan hệ.

**Vì sao `employee_facts` không phải EAV tùy tiện.** Nó chỉ giữ *dữ kiện pháp luật theo ngày* mà gói khai báo (cư trú thuế, bảo hiểm đóng nơi khác, W-4). Khóa không khai báo bị từ chối, giá trị kiểm theo kiểu, không có khóa do người dùng tạo. Thứ gì lõi đọc thì phải là cột có kiểu. Đây là cách `setting.legal_entity_values` đang làm.

### C.3 Dòng kết quả

```go
package pay

type ItemClass string

const (
	EarningItem          ItemClass = "earning"           // cộng vào gross và cost
	ContributionBaseItem ItemClass = "contribution_base" // căn cứ đóng: hiện ra, không cộng
	ContributionItem     ItemClass = "contribution"      // người lao động đóng, trừ khỏi net
	TaxBaseItem          ItemClass = "tax_base"          // miễn thuế, giảm trừ, thu nhập tính thuế
	TaxItem              ItemClass = "tax"               // khấu trừ thuế, trừ khỏi net
	EmployerItem         ItemClass = "employer"          // cộng vào cost, không chạm net
)

type PayItem struct {
	Code   string    `json:"code"` // "earned", "vn.si"
	Class  ItemClass `json:"class"`
	Amount int64     `json:"amount"` // đơn vị nhỏ nhất của tiền tệ
}
```

`code` và `class` cùng nhau định danh một khoản: hai phần của BHXH là cùng `vn.si`, khác `class`. Khoản căn cứ tách làm hai loại để giao diện xếp được vào đúng nhóm mà không cần biết tên khoản. `gross`, `net`, `cost` chỉ được cộng ở một hàm, `pay.NewAmounts`.

### C.4 Các mốc thời gian

| Mốc | Lưu ở | Dùng cho |
| --- | --- | --- |
| Hiệu lực việc làm | `employees.hire_date`, `termination_date` | Ai có trong bảng lương |
| Ngày ký hợp đồng | `contracts.signed_on` *(mới)* | Ưu tiên khi có nhiều hợp đồng |
| Kỳ hưởng lương, kỳ lương | `payrolls.period_*` | Ngày công, chọn tham số bảo hiểm |
| Kỳ gốc của khoản điều chỉnh | `payroll_adjustments.source_period` | Truy lĩnh, truy thu |
| Ngày trả dự kiến | `payrolls.pay_date` *(mới)* | Ghi nhận thuế, chọn tham số thuế, quý kê khai |
| Ngày trả thực tế | Chưa có | Đi cùng trả lương qua ngân hàng; trước đó `pay_date` là cam kết và sửa được đến khi chốt |
| Ngày ghi nhận thuế | Suy ra từ `Element.Recognition` | VN và Mỹ: ngày trả |
| Kỳ đóng bảo hiểm | Suy ra từ `Element.Recognition` | VN: tháng của kỳ lương |
| Hiệu lực chính sách | `effective_from` | Chọn phiên bản |
| Ngày ban hành (cơ quan công bố) | `promulgated_on` trong `basis` | Giải thích; nhận ra luật hồi tố |
| Ngày duyệt (công ty chấp nhận) | `policy_reviews.decided_at`, `policy_changes.approved_at` | Ai biết gì, khi nào |
| Ngày tính | `payrolls.computed_at` | |
| Ngày hạch toán | `record.documents.date` | Khóa sổ |

**Bitemporal: có cho chính sách, gần như miễn phí; không cho phần còn lại.** Lần duyệt và thay đổi chỉ thêm, không sửa, nên có sẵn cả hai trục: *luật có hiệu lực khi nào* (`effective_from`) và *hệ thống biết khi nào* (`decided_at`, `approved_at`). Nhân viên, hợp đồng, bảng công không cần: "lúc chốt đã dùng gì" có ảnh chụp trả lời, "ai đổi" có audit trả lời.

## D. Đặc tả gói localisation

### D.1 Gói Go và policy bundle là hai thứ

| | Gói Go `localisation/vn` | Policy bundle `vn` |
| --- | --- | --- |
| Chứa | Phương pháp, trường điều kiện, kiểm tra, báo cáo, adapter | Khoản, quỹ, sắc thuế, tham số, điều kiện, loại định danh |
| Dạng | Code | Dữ liệu, không thực thi |
| Phiên bản | Cùng mmerp | `revision` riêng, ví dụ `2026-07-01` |
| Phát hành | Nâng cấp mmerp | Kèm binary, hoặc một file nhập qua màn hình |
| Ai áp dụng | Người vận hành máy chủ | Người có quyền duyệt quy định |

```
internal/modules/hrm/
├── pay/                     bundle.go, check.go, policy.go, method.go, compute.go
│   └── testdata/            Xland, Singapore
└── localisation/
    └── vn/
        ├── bundle.json      policy bundle gốc
        ├── bundle.go        Extension, nối với hrm.legal_params
        ├── calc.go          thu nhập, tăng ca; gọi engine
        └── (sau T1: phép, nghỉ việc, báo cáo)
```

### D.2 Contract của gói Go

```go
package pay

// Extension is what a country adds in code to what its bundle says. The zero Extension is
// a country with a bundle only.
type Extension struct {
	Methods map[string]Method
	// Provides are the capabilities its code serves; a bundle cannot claim them by itself.
	Provides []Capability
}

// Method reads its arguments once per policy and returns the calculation. Once released its
// meaning never changes: another way to compute is another name.
type Method func(args json.RawMessage, p *Policy) (Calc, error)

// Calc computes the shares on a base, unrounded.
type Calc func(base decimal.Decimal) Shares
```

Đây là contract của PR 1. Trường điều kiện riêng, facts, phép, nghỉ việc và báo cáo vào `Extension` cùng việc đầu tiên cần chúng.

Luồng dùng: `pay.Parse(file, ext)` đọc và kiểm → `bundle.Resolve(ext, period, jurisdiction)` ra `*Policy` cho một kỳ (ngày đầu, ngày cuối, ngày trả) và một nơi → `policy.Compute(mode, cases)`.

Danh mục phương pháp dùng chung, giữ nhỏ có chủ ý:

| Phương pháp | Nghĩa | Có từ |
| --- | --- | --- |
| `rate_share` | Căn cứ × tỷ lệ của từng bên | Đợt 1 |
| `brackets` | Lũy tiến từng phần, theo kỳ hoặc quy năm | Đợt 1 |
| `rate` | Một tỷ lệ trên căn cứ, chỉ phía người lao động | N3 |
| `fixed`, `per_unit` | Số cố định; đơn giá × số lượng | Đợt 2 |
| `table_rate` | Tỷ lệ hoặc số tiền tra theo khoảng của một trường | Đợt 2. Trước đó viết thành nhiều dòng điều kiện, mỗi dải một dòng |
| `total_then_split` | Làm tròn tổng, một bên lấy phần dư (CPF) | Gói thử Singapore |

**Gói Go là tùy chọn.** Nước không có code dùng `Extension` rỗng. Đây là điều kiện để một đối tác không có mã nguồn triển khai được nước mới ([G.5](#g5-acceptance-test-nước-mới-không-có-mã-nguồn)).

### D.3 Policy có kiểu

Khoản lương, quỹ và sắc thuế là **cùng một kiểu**, `Element`. Sáu câu hỏi, sáu chỗ riêng:

```go
type Policy struct {
	Params   []Param   // dated values, by jurisdiction
	Elements []Element // earnings, contributions, taxes, deductions
	Tags     []Tag     // what a base may include: "vn.insured"
	Calendar Calendar  // fiscal year start
}

type Element struct {
	ID           string            // "vn.si", "x.meal": never reused, never renamed
	Names        map[string]string // by language
	Class        Class
	Jurisdiction string
	From         Date
	Replaces     []string // ids this one takes over from, their year-to-date included

	Who      []Rule   // eligibility: first match wins, the last matches all; picks how
	Rank     Rank     // which contract counts first
	Base     Base     // dependency: every element, tag or quantity it reads, plus floor and cap
	Window   Window   // accumulation: none, month, fiscal_year
	Prorate  Prorate  // none, paid_days, employed_days
	Rounding Rounding // unit, direction, which share takes the rest

	Recognition Recognition // period_end or pay_date
	Retro       Retro       // recompute, at_payment, report_only
	Guards      map[string]Guard
	Posting     PostingRef
	Reports     []ReportRef
}

type Rule struct {
	ID       string // stable too, so a trace and a merge can name the row
	When     []Condition
	Coverage Coverage // covered, covered_elsewhere, not_covered, suspended
	Method   string   // calculation, from the closed catalogue
	Args     json.RawMessage
}
```

| Mối quan tâm | Chỗ duy nhất | Không nằm trong |
| --- | --- | --- |
| Eligibility | `Who[].When`, `Coverage` | Phương pháp: phương pháp không bao giờ tự quyết ai được hưởng |
| Calculation | `Who[].Method`, `Args` | Điều kiện |
| Dependency | `Base` | Phương pháp: nó chỉ thấy những gì `Base` khai |
| Accumulation | `Window` | Phương pháp: engine đưa số lũy kế vào |
| Proration | `Prorate` | Tỷ lệ hay đơn giá |
| Rounding | `Rounding` | Phương pháp trả về số chưa làm tròn |

**Dependency: sửa một điểm.** Bản trước nói pha cố định là đủ. Không đủ khi một khoản tính trên khoản khác cùng pha. Vì `Base` khai mọi thứ một khoản đọc, engine sắp thứ tự trong pha và từ chối vòng ngay khi lưu, nêu đường đi `x.a → x.b → x.a`. Giữa các pha vẫn cố định: thu nhập → đóng góp → thuế → khấu trừ sau thuế → `net`.

**PR 1 chỉ có phần đang cần**: `ID`, `Names`, `Class`, `Jurisdiction`, `From`, `Who`, `Base`. `Base` gồm tag cộng vào, khoản trừ ra, các mức giảm trừ, sàn, trần: giảm trừ thuộc *căn cứ*, không thuộc phương pháp. Trường khác vào cùng việc đầu tiên đọc nó. Bundle được đọc nghiêm ngặt, nên khai một trường engine chưa hiểu là lỗi, không phải bị bỏ qua.

**Đây không phải rule engine.** Không suy diễn nhiều bước, không tác dụng phụ, không biểu thức. Toán tử điều kiện: `=`, `in`, `<`, `>=`, `between`.

**Trường điều kiện và số lượng** là tập đóng, mỗi cái có kiểu, nhãn và pha sẵn sàng:

- Điều kiện: `contract_category`, `contract_months`, `contract_rank`, `insured_elsewhere`, `pension_eligible`, `tax_residency`, `age`, `seniority_months`, `job_title`, `site`, `unpaid_days`, `paid_after_termination`, `taxable_payment`.
- Số lượng: `paid_days`, `worked_days`, `unpaid_days`, `overtime_hours`, `dependents`, `entered`.

**Phương pháp dùng chung:** `fixed`, `rate`, `rate_share`, `per_unit`, `brackets`, `table_rate`, `total_then_split`. `brackets` nhận `basis`: theo kỳ hoặc quy năm. Nghĩa của một phương pháp đóng băng khi phát hành.

**Từ vựng này đủ đến đâu?** Dòng có dấu ✓ đã chạy trong test ở PR 1; phần còn lại đối chiếu trên giấy. Khoản doanh nghiệp ở [G.4](#g4-khoản-lương-khó), một nước hoàn chỉnh ở [G.5](#g5-acceptance-test-nước-mới-không-có-mã-nguồn).

| Quy tắc | Diễn đạt được | Còn trong Go |
| --- | --- | --- |
| VN: BHXH, BHYT, BHTN, công đoàn, quy tắc 14 ngày, lũy tiến, giảm trừ ✓ | Có | — |
| VN: TNLĐ-BNN riêng, hợp đồng thứ hai | Có | — |
| VN: khấu trừ 10%, 20% | Có | — |
| Xland bản thuế: hợp đồng tạm một tỷ lệ trên căn cứ riêng, trần theo năm từ 06/04, thuế cộng dồn theo tháng ✓ | Có, không dòng Go nào | — |
| Xland bản tháng: bốn quỹ, tỷ lệ theo tuổi, bốn bậc, người phụ thuộc, thuế địa phương, đổi giữa năm ✓ | Có, không dòng Go nào | — |
| VN: tăng ca | Hệ số, giới hạn | Cách dựng đơn giá giờ; hạn mức giờ miễn thuế |
| VN: cộng phép, trợ cấp thôi việc, quyết toán, D02-LT | Chỉ các con số | Thuật toán, mẫu biểu |
| Singapore: CPF ✓ (lương thường trên 750 SGD, công dân) | Có, mỗi dải tuổi một dòng, thêm phương pháp `total_then_split` | Xếp OW/AW theo ngày trả; trần AW theo năm |
| Mỹ: Social Security, Medicare | Có, cửa sổ `year` | Phương pháp thuế liên bang và bang |
| Nhật: 標準報酬月額 | Phần tỷ lệ | Xác định bậc; 年末調整 |

### D.4 Vòng đời bundle

Bundle bất biến được **cài vào database** (biết đang có gì, quay lại được) nhưng **không sửa được** (biết đâu là luật). Hai phương án bị loại: mặc định chỉ trong Go (cập nhật luật phải deploy) và dòng sửa được (mất nguồn gốc sau lần sửa đầu, như `hrm.legal_params` hiện nay).

#### Bốn ngày khác nhau

| Ngày | Nghĩa | Ví dụ |
| --- | --- | --- |
| `promulgated_on` | Cơ quan nhà nước ban hành | 15/11/2026 |
| `installed_at` | Bundle có mặt trong hệ thống | 01/12/2026 |
| `decided_at` | Công ty duyệt | 05/12/2026 |
| `effective_from` | Quy định bắt đầu áp dụng | 01/01/2027 |

**Duyệt trước, tự áp đúng ngày.** Không có job nào "bật" quy định: engine chọn phiên bản theo ngày của kỳ hoặc ngày trả, nên bundle duyệt ngày 05/12 không đổi gì của tháng 12 và tự đúng cho tháng 1, kể cả khi máy chủ tắt đêm giao thừa. Màn hình duyệt tách hai nhóm: *đổi từ ngày tương lai* và *đổi giá trị đang hoặc đã áp dụng*; nhóm sau đi vào [hồi tố](#f5-sửa-sai-và-hồi-tố).

**Cảnh báo chưa xử lý:**

| Tình huống | Hệ thống làm |
| --- | --- |
| Bundle đã cài, chưa quyết định, có thay đổi chạm kỳ sắp chạy | Thông báo người có quyền trước ngày hiệu lực 30, 7, 1 ngày; hiện trên tổng quan HRM |
| Tạo bảng lương trong tình huống trên | Tạo được, có dải cảnh báo nêu từng thay đổi |
| Gửi duyệt bảng lương đó | **Chặn** khi đủ ba điều: cập nhật chưa được quyết định; đã đến ngày áp dụng cho kỳ này; và *thật sự ảnh hưởng*, tức chính sách phân giải cho kỳ này khác nhau khi có và không có cập nhật |
| Tính, tính lại, mô phỏng bảng lương đó | Luôn được |
| Hoãn | Cần `hrm.policy.approve`, lý do và **ngày hết hoãn**. Quá ngày thì chặn trở lại |
| Không có bundle nào được cài | Mỗi bundle ghi `covers_until`, ngày cuối nhà phát hành cam kết đã rà luật. Kỳ vượt ngày này: cảnh báo |

Dòng cuối cần thiết vì bản on-premise không có Internet không thể biết có luật mới. `covers_until` biến "không biết" thành "biết là chưa rà".

#### Danh tính

- Mỗi object có `ID` theo không gian tên: `vn.…` của bundle, `x.…` của khách. Không đổi tên, không dùng lại, kể cả sau khi ngừng.
- Dòng điều kiện có `ID` riêng. Bậc thuế không có: bảng bậc so sánh như một khối, vì "bậc 3" không có nghĩa khi số bậc đổi.
- Phiên bản của một object: `(ID, jurisdiction, effective_from)`, cộng dấu vân tay của nội dung.
- Ngừng dùng: `retired_from`. Thay thế: `Replaces`, để lũy kế năm và lịch sử nối tiếp.

#### Kế thừa, ghi đè và không rõ nguồn

Hai giá trị bằng nhau **không** có nghĩa là kế thừa. Một công ty cố ý chốt 8 % và một công ty chưa từng đụng tới con số đó trông giống hệt nhau hôm nay, và khác hẳn nhau khi luật đổi. Ý định vì vậy được lưu, không suy ra:

| Trạng thái | Lưu thế nào | Khi bundle đổi giá trị |
| --- | --- | --- |
| **Kế thừa** | Không có dòng trong `policy_changes` | Theo bundle |
| **Ghi đè có chủ ý** | Có dòng, `origin = user`, dù giá trị trùng bundle | Giữ; hỏi |
| **Không rõ nguồn** | Có dòng, `origin = legacy_unknown` | Giữ; hỏi, và nhắc làm rõ |

**Chuyển `legal_params` theo bằng chứng, không theo giá trị.** Mọi lần sửa qua ứng dụng đều ghi `hrm.legal_param_changed` vào `audit.log` kèm khóa và ngày hiệu lực, và nhật ký này không bao giờ bị xóa:

| Dòng trong `legal_params` | Bằng chứng | Kết quả |
| --- | --- | --- |
| Có bản ghi audit cho đúng khóa và ngày | Có người đã lưu nó | `origin = user`, **kể cả khi trùng bản gốc**; người soạn lấy từ audit |
| Không có audit; khóa, ngày và giá trị đúng là dòng migration đã nạp | Chưa ai đụng tới | Kế thừa |
| Không có audit; khác dòng đã nạp | Sửa thẳng bằng SQL, hoặc nhật ký thiếu | `origin = legacy_unknown` |

Không dòng nào biến mất âm thầm: migration ghi số dòng của từng loại vào `audit.log`, màn hình liệt kê các dòng `legacy_unknown` để người dùng chọn *giữ* hoặc *trở về kế thừa*. Kết quả tính lương trước và sau migration giống nhau ở cả ba loại.

#### So sánh ba chiều

**P** là bundle đang dùng, **C** là thay đổi của khách, **N** là bundle mới. So theo từng phiên bản object, rồi từng trường. Thay đổi lưu trọn object; phép gộp chỉ tạo *đề xuất*, không bao giờ tự áp.

| # | Tình huống | Mặc định | Người dùng phải làm |
| --- | --- | --- | --- |
| 1 | P = N, có C | Giữ C | Không |
| 2 | P ≠ N, không có C | Nhận N | Xem trong danh sách khác biệt |
| 3 | C = N | **Giữ C**, đánh dấu "trùng bundle". Kết quả tính không đổi nên không chặn việc duyệt | Chọn: *trở về kế thừa* (`returned`) hoặc *giữ ghi đè*. Với `statutory_update` và `bundle_correction`, gợi ý sẵn là trở về kế thừa, vì mục đích của chúng là chờ bundle |
| 4 | P ≠ N, C sửa *trường khác* | Đề xuất bản gộp: N cộng phần C đã sửa | Xác nhận bản gộp |
| 5 | P ≠ N, C sửa *cùng trường* | Không có | Chọn N, giữ C, hoặc nhập số khác |
| 6 | N có phiên bản mới từ ngày sau C | Không có. Gợi ý: pháp định thì theo N từ ngày đó, chính sách công ty thì C tiếp tục nếu còn trong giới hạn | Chọn |
| 7 | Phương pháp hoặc cấu trúc của object đổi | Không gộp | Dùng N, hoặc soạn lại C trên N; editor điền sẵn những trường còn nghĩa |
| 8 | N xóa object hoặc trường mà C sửa | Theo N, ngừng C | Xác nhận; hoặc giữ thành object riêng `x.…` |
| 9 | N thay object A bằng B (`Replaces`) | Theo B, lũy kế nối tiếp | Quyết định C của A có áp vào B không; không tự chuyển |
| 10 | C không đổi nhưng thành sai vì N đổi thứ khác | [Kiểm sau phân giải](#kiểm-sau-khi-phân-giải) chặn | Sửa C trước khi duyệt |
| 11 | N thêm quỹ mới, khách đã tự tạo `x.…` cho cùng quỹ | Không đoán được | Trả lời "có phải cùng một quỹ?"; nếu phải, ngừng `x.…` từ ngày hiệu lực |

Tình huống 11 là nguy hiểm nhất vì mỗi bên đều hợp lệ mà người lao động bị trừ hai lần. Câu hỏi được hỏi mỗi khi N thêm object cùng `class` và khách có object `x.…`.

Duyệt bundle là **một giao dịch**: mọi quyết định ở trên cùng có hiệu lực, hoặc không gì cả. Quay lại là duyệt lại bundle trước; các thay đổi cũ còn nguyên vì không bị sửa.

#### Nguồn gốc của từng giá trị

Sau phân giải, mỗi trường mang chuỗi nguồn, lưu trong `payrolls.policy`:

```json
{ "path": "vn.oa/who.default/args.employer", "value": "0.003",
  "from": [
    { "layer": "bundle", "revision": "vn-2026-07", "value": "0.005", "basis": "Luật 84/2015/QH13, Điều 43" },
    { "layer": "exception", "change": 31, "value": "0.003", "basis": "Văn bản chấp thuận số …",
      "until": "2028-12-31", "by": 4, "approved_by": 1 }
  ] }
```

Phần tử cuối thắng; các phần tử trước cho biết đã thay cái gì. (Mức 0,3 % là ví dụ về ngoại lệ có thời hạn; căn cứ pháp lý cần kế toán đối chiếu.)

#### Độc lập với deploy đến mức nào

| Nội dung | Phân phối bằng file, không deploy | Vì sao |
| --- | --- | --- |
| Tham số, bậc, tỷ lệ, trần, sàn | Có | Dữ liệu |
| Object mới dùng phương pháp và trường sẵn có | Có | Dữ liệu |
| Điều kiện, ưu tiên, mốc ghi nhận, `Guard` | Có | Dữ liệu |
| Tên hiển thị, ví dụ kiểm thử, `covers_until` | Có | Dữ liệu |
| Phương pháp, trường điều kiện, số lượng mới | **Không** | Code |
| Tờ khai, báo cáo, phép, trợ cấp thôi việc | **Không** | Code |
| Ngôn ngữ giao diện mới | **Không** | Biên dịch vào frontend |

Bundle không khai "cần mmerp phiên bản mấy" bằng tay. Hệ thống đọc nội dung, tìm phương pháp hay trường mà binary không có, và nói đúng tên thứ thiếu.

**File bundle mang theo ví dụ kiểm thử** (`examples`: đầu vào và từng khoản mong đợi). Hệ thống chạy chúng khi cài; sai một đồng là không duyệt được. Nhờ vậy người viết bundle chứng minh được nó đúng ý mình mà không cần mã nguồn, và người nhận kiểm lại được. File không chứa code nên không thể chạy gì, nhưng người nhận vẫn cần biết nó đến từ ai: bản đầu ghi tên nhà phát hành và dấu vân tay; chữ ký số để sau.

### D.5 Bundle Việt Nam

Ở `internal/modules/hrm/localisation/vn/bundle.json`. Bản đầu tiên mô tả đúng cách tính khi đó; hai object trong bản ấy:

```json
[
    {
      "id": "vn.si",
      "names": {"vi": "BHXH", "en": "Social insurance"},
      "class": "contribution",
      "from": "2026-01-01",
      "base": {"include": ["vn.insured"], "cap": {"of": "$vn.base_salary", "times": "$vn.insurance_cap_multiplier"}},
      "who": [
        {"id": "absent", "when": [{"fact": "unpaid_days", "op": ">=", "value": "$vn.insurance_skip_days"}], "coverage": "suspended"},
        {"id": "insured", "coverage": "covered", "method": "rate_share", "args": {"employee": "$vn.si_employee", "employer": "$vn.si_employer"}}
      ]
    },
    {
      "id": "vn.pit",
      "names": {"vi": "Thuế TNCN", "en": "Personal income tax"},
      "class": "tax",
      "from": "2026-01-01",
      "base": {
        "include": ["vn.taxable"],
        "deduct": ["contributions"],
        "allowances": [{"amount": "$vn.personal_deduction", "per": "personal_allowances"}, {"amount": "$vn.dependent_deduction", "per": "dependents"}]
      },
      "who": [{"id": "resident", "coverage": "covered", "method": "brackets", "args": {"table": "$vn.pit_brackets"}}]
    }
]
```

Mọi con số là tham số (`$vn.…`), nên đổi luật là thêm một dòng tham số có ngày.

**Từ bundle `2026-12.5` (N2d)**, cùng cấu trúc có thêm dòng: mỗi quỹ một bảng diện tham gia riêng, `vn.oa` (TNLĐ-BNN) tách khỏi `vn.si`. Danh sách trường hợp, gồm cả những trường hợp luật chưa rõ, ở [products/hrm.md](../products/hrm.md#who-joins-which-fund). `vn.pit` nhận "không cư trú" và "trả sau khi nghỉ việc" ở N3.

Bốn lớp không được lẫn vào nhau:

| Lớp | Nằm ở | Ví dụ |
| --- | --- | --- |
| Khả năng của engine | `pay`, không nhắc tới nước nào | Chọn dòng đầu tiên đúng, giữ dấu vết, đánh dấu số tạm tính |
| Quy tắc diện tham gia | `who` và `classifications` của bundle | "Hợp đồng thử việc ký riêng: không thuộc diện BHXH" |
| Chính sách đã xác minh | Dòng không có `unsettled` | Người hưởng lương hưu: cơ quan BHXH đóng BHYT (văn bản hợp nhất Luật BHYT, Điều 13) |
| Trường hợp luật chưa rõ | Dòng có `unsettled` kèm câu hỏi | KPCĐ của người đóng BHXH ở nơi khác |

Dòng có `unsettled` tính ra số để xem, không bao giờ để trả: bảng lương có người thuộc dòng đó không gửi duyệt được. Khi có câu trả lời, sửa là một bundle mới bỏ `unsettled`, không phải đổi code.

Ma trận bảo hiểm khi làm nhiều nơi. Căn cứ: trả lời của BHXH Việt Nam, tháng 11/2026 [4].

| Quỹ | Hợp đồng giao kết đầu tiên | Hợp đồng thứ hai | `Coverage` thứ hai |
| --- | --- | --- | --- |
| BHXH, BHTN | Đóng | Không | `covered_elsewhere` |
| BHYT | Đóng, theo hợp đồng đóng BHXH | Không | `covered_elsewhere` |
| TNLĐ-BNN | Người sử dụng lao động đóng | Người sử dụng lao động đóng | `covered` |

Khoản trả thay bảo hiểm (Bộ luật Lao động, Điều 168.3) phát sinh khi không ai đóng, hoặc khi người đóng không phải một người sử dụng lao động khác, ví dụ người đang hưởng lương hưu (cơ quan BHXH đóng BHYT). Nơi làm thứ hai **không** nợ khoản này. Nếu kết quả điều kiện chỉ là `bool` thì hai ca trên lẫn vào nhau và công ty trả thừa; vì vậy nó là một lý do.

`vn.oa` (TNLĐ-BNN) có bảng riêng, không có dòng "đang đóng ở nơi khác". KPCĐ cho hợp đồng thứ hai chưa có căn cứ rõ ràng nên để `unsettled`.

Ví dụ: hợp đồng thứ hai, lương 20.000.000 đ. BHXH, BHYT, BHTN = 0; TNLĐ-BNN = 0,5% × 20.000.000 = 100.000 đ; trả thay = 0.

### D.6 Bundle Singapore (chỉ trong test)

Dùng để kiểm từ vựng của engine, không phát hành. Số liệu CPF từ 01/01/2026 [6][7].

| Quy tắc CPF | Biểu diễn |
| --- | --- |
| Tỷ lệ theo tuổi: ≤55 là 17/20; >55–60 là 16/18; >60–65 là 12,5/12,5; >65–70 là 9/7,5; >70 là 7,5/5 | Phương pháp `table_rate`, chiều `age` |
| Trần lương thường (OW) 8.000 SGD/tháng | `Cap` |
| Trần lương bổ sung (AW) = 102.000 − OW chịu CPF trong năm | Trần theo năm, đọc `Case.Before` |
| OW nếu thuộc công việc tháng đó và trả trước ngày 14 tháng sau, nếu không là AW | Tag khoản lương + `pay_date` |
| Thường trú nhân năm 1, năm 2 có bảng riêng | Fact `sg.pr_since`, một dòng điều kiện cho mỗi bảng |
| Lương 500–750 SGD: phần nhân viên tăng dần | Phương pháp riêng của gói |
| Tổng làm tròn đến đô la; phần nhân viên bỏ số lẻ; phần công ty = tổng − phần nhân viên | Phương pháp `total_then_split`: hai phần *không độc lập* |

Kiểm: 40 tuổi, OW 9.000 SGD → căn cứ 8.000; tổng 37% = 2.960; nhân viên 20% = 1.600; công ty 1.360.

Dòng cuối cho thấy vì sao danh mục phương pháp phải mở về phía code: "căn cứ × tỷ lệ cho mỗi bên" không đủ ngay ở nước thứ hai, và cách sửa đúng là thêm một phương pháp có test, không phải cho phép viết công thức.

### D.7 Đối chiếu bốn nước

| | Lõi | Bundle | Gói Go | **Phải sửa lõi** |
| --- | --- | --- | --- | --- |
| **Việt Nam** | Kỳ tháng, chứng từ, facts, `pay_date` | Mọi scheme bảo hiểm và thuế, điều kiện, vùng | Phép, trợ cấp, hạn mức tăng ca miễn thuế, mẫu biểu | `items`, `pay_date`, đợt ngoài kỳ, person (đều trong lộ trình) |
| **Singapore** | Như trên, `Prior` theo năm | Bảng tuổi × lương, trần OW/AW | Tách OW/AW, làm tròn CPF | Số lẻ tiền tệ; làm tròn theo bước; hai phương pháp mới |
| **Mỹ** | `Prior`, jurisdiction theo đường dẫn | Trần Social Security 184.500 USD, ngưỡng 200.000 USD của Additional Medicare [8]; bảng thuế bang | Từng bang, địa phương; thỏa thuận miễn khấu trừ giữa các bang [9]; tiền trả bổ sung 22%/37% [8] | **Kỳ tuần/hai tuần** (`MonthPeriod`, bảng công theo kỳ); **lương giờ**; công theo nơi làm trong kỳ |
| **Nhật** | Facts có ngày, đợt thưởng | Bậc 標準報酬月額, trần thưởng 1,5 triệu yên/tháng của 厚生年金 [10] | Xác định bậc từ lương tháng 4–6, áp dụng từ tháng 9 [11]; 年末調整 | Tiền tệ không số lẻ (đã hợp); năm phép theo ngày vào làm |

Hai điểm đáng nói:

- **Nhật có trạng thái được *xác định*, không được *tính*.** Bậc lương giữ một năm; thuế cư trú do thành phố thông báo, trừ từ tháng 6 đến tháng 5 năm sau [12]. Cả hai vào `employee_facts`: một cái do việc định kỳ của gói đề xuất và HR xác nhận, một cái HR nhập. Engine vẫn thuần.
- **Mỹ là giới hạn thật.** Contract chứa được cấu trúc, nhưng tự bảo trì bảng thuế của các bang và hàng nghìn địa phương không phải việc của đội này. Nếu vào Mỹ, phần thuế nên là tích hợp với nhà cung cấp qua `internal/integration/`. Tích hợp đó gọi mạng nên không nằm trong engine: kết quả được lấy trước rồi thành đầu vào.

### D.8 Thuế: tách năm việc

| Việc | Nơi xử lý ở VN |
| --- | --- |
| Nghĩa vụ thuế năm | `finalise` trong báo cáo quyết toán |
| Khấu trừ | `Element` `vn.pit` |
| Kê khai | `Reports`: 05/KK theo quý của ngày ghi nhận |
| Nộp thuế | `accounting`: thanh toán khoản `pit_payable` |
| Quyết toán | `Reports`: 05/QTT. Nhật làm khác: một item trong bảng lương tháng 12 |

Lõi chỉ biết item `class = tax` và cho phép có nhiều item như vậy (liên bang, bang, thành phố). Chứng từ khấu trừ thuế là một `Report`; bản điện tử có chữ ký số là tích hợp riêng.

### D.9 Hạch toán

#### Hiện trạng

`posting.lines` có `kind`, đơn vị, đối tác, số tiền; `accounting.rules` có khóa là `kind`; `kind` khai báo trong Go lúc khởi động. Vì vậy quỹ tự tạo không có chỗ giữ danh tính, và một nước không có gói Go không khai được `kind` nào.

#### Đề xuất: `kind` chung, cộng danh tính

Thêm `item text NULL` vào `posting.lines` và `accounting.entry_lines`: `ID` của khoản hoặc quỹ. `kind` nói *bản chất kinh tế*, `item` nói *cái nào*.

| `kind` chung mới | Nghĩa |
| --- | --- |
| `payroll_earning_expense` | Chi phí thu nhập |
| `payroll_contribution_expense` | Chi phí phần công ty đóng |
| `payroll_contribution_payable` | Phải nộp cho quỹ, cả hai phần |
| `payroll_tax_payable` | Thuế đã khấu trừ |
| `payroll_deduction_payable` | Khấu trừ khác giữ hộ |

Các `kind` hiện có của Việt Nam giữ nguyên, nên mẫu Thông tư 133/99 không đổi. `Element.Posting` chọn `kind` cho vế chi phí và vế phải trả.

| Điểm mở rộng | Thiết kế | Khi nào xây |
| --- | --- | --- |
| Account mapping | `accounting.rules` khóa `(kind, item)`; dòng có `item` thắng, không có thì theo `kind` | Cùng khoản lương tự tạo |
| Expense và liability | Hai `kind` trên một `Element`, hai quy tắc | Như trên |
| Cost center | Hôm nay là `org_unit_id`. Tách riêng khi `accounting` có cost center | Chưa |
| Accounting dimensions | Thêm trường vào `posting.Line` khi `accounting` đọc được; giữ chỗ trước chỉ tạo cột không ai dùng | Chưa |
| Statutory report mapping | `Element.Reports`: `(report, field)`. Báo cáo trong Go cộng theo ánh xạ thay vì theo tên quỹ. Object `x.…` không có ánh xạ, và kiểm tra nói rõ điều đó | Báo cáo VN chuyển dần |

**Bẫy về riêng tư.** Hiện mỗi dòng hạch toán theo phòng ban gộp ít nhất ba người (`postingMinLines`, `payroll.go:325`) để sổ cái không lộ lương. Tách theo `item` phá điều này: khoản chỉ một người nhận sẽ hiện nguyên số của họ. Vì vậy ngưỡng áp cho từng `(item, đơn vị)`: chưa đủ ba người thì gộp lên pháp nhân; vẫn chưa đủ thì **bỏ `item`**, chỉ giữ `kind`. Danh tính đầy đủ luôn còn trong `payroll_lines` đã mã hóa.

Dòng cũ không có `item` và vẫn khớp quy tắc theo `kind`, nên không cần chuyển dữ liệu.

### D.10 Ma trận khả năng

Mỗi bundle khai nó phục vụ được tới đâu, để không ai tưởng "có gói nước X" nghĩa là đủ mọi thứ. Đủ tám mục, mỗi mục `supported`, `partial` hoặc `unsupported`; `partial` phải nói thiếu gì.

| Khả năng | Việt Nam | Xland (thử) |
| --- | --- | --- |
| `payroll_calculation` | partial: chưa có thưởng, đợt trả ngoài kỳ | supported |
| `taxation` | partial: chỉ người cư trú, biểu lũy tiến | supported |
| `statutory_contributions` | partial: chưa có mức sàn, tháng đóng theo thỏa thuận, các trường hợp luật chưa rõ | supported |
| `annual_reconciliation` | partial: theo từng hồ sơ | unsupported |
| `statutory_reporting` | partial: D02-LT, 05/KK, 05/QTT; chưa có chứng từ khấu trừ | unsupported |
| `leave` | partial: chưa trừ nghỉ không lương dài | unsupported |
| `termination_benefits` | partial: kỳ đã trả thì chưa | unsupported |
| `electronic_filing` | unsupported | unsupported |

Kiểm khi đọc bundle: khai `taxation` mà không có sắc thuế nào, hoặc ngược lại, là lỗi. Năm mục cuối chỉ code làm được, nên bundle chỉ khai được khi gói Go của nước đó nhận phần ấy; một file nhập vào không thể tự nhận có tờ khai. Chưa có màn hình riêng cho ma trận này.

**Phạm vi cho đối tác trước mắt (Q3):** ba mục đầu, trong khả năng của engine.

## E. Ví dụ cấu hình và UX

### E.1 Quyền

| Quyền | Phạm vi | Làm được |
| --- | --- | --- |
| `hrm.policy.company` | Pháp nhân | Soạn `company_policy`, tạo khoản lương; có hiệu lực ngay khi qua kiểm tra, hoặc qua duyệt nếu công ty bật |
| `hrm.policy.edit` (thay `hrm.legal_param.manage`) | Cả tenant | Soạn `statutory_update`, `bundle_correction`, `exception`; cài bundle |
| `hrm.policy.approve` | Cả tenant | Duyệt, hoãn, từ chối ba loại trên và bundle; duyệt đề xuất hồi tố |

Người soạn không tự duyệt được, dù giữ cả hai quyền. Màn hình hỏi "vì sao bạn đổi?" bằng bốn lựa chọn tiếng Việt thường, không hiện tên kỹ thuật của `kind`: *Luật mới* · *Bộ quy định ghi sai* · *Chính sách công ty* · *Được phép làm khác luật chung*. Lựa chọn nào không hợp với trường đang sửa thì mờ đi, kèm lý do.

### E.2 Màn hình "Quy định & mức đóng"

Thay `LegalParamsPage`. Nhóm theo quỹ và sắc thuế, mỗi tham số một dòng thời gian, ô nhập theo kiểu:

```
Thuế TNCN › Biểu lũy tiến theo tháng                     [Đổi từ ngày…]
Đang áp dụng: từ 01/01/2026 · bản gốc
┌────────────────────────────┬──────────┐
│ Phần thu nhập tính thuế    │ Thuế suất│
│ Đến 10.000.000             │   5 %    │
│ 10.000.000 – 30.000.000    │  10 %    │
│ 30.000.000 – 60.000.000    │  20 %    │
│ 60.000.000 – 100.000.000   │  30 %    │
│ Trên 100.000.000           │  35 %    │
└────────────────────────────┴──────────┘
Lịch sử: 01/01/2026 bản gốc   [So sánh]  [Mô phỏng trên bảng lương…]
```

Lưu bên dưới vẫn là `[[10000000,0.05],…,[null,0.35]]`, đúng định dạng hôm nay.

### E.3 Mười một thao tác của quản trị viên lương

| Thao tác | Làm trên màn hình | Đổi object | Đợt |
| --- | --- | --- | --- |
| Đổi mức giảm trừ | Nhập số mới, từ ngày | Tham số | 1 |
| Đổi số bậc thuế | Thêm, bớt dòng trong bảng bậc | Tham số `brackets` | 1 |
| Đổi tỷ lệ đóng | Nhập % của từng bên | Tham số | 1 |
| Đổi trần, sàn | Chọn mức tham chiếu và số lần, hoặc nhập số tiền | Tham số; `Element` nếu đổi mức tham chiếu | 1; 3 |
| Tạo quỹ mới | Form dưới đây | `Element` `x.…` | 3 |
| Tạo khoản phụ cấp | Form dưới đây | `pay_components` | 2 |
| Đổi điều kiện áp dụng | Sửa bảng điều kiện | `Element` | 3 |
| Đổi ưu tiên hợp đồng | Chọn: *ký trước* / *hiệu lực trước* / *lương cao nhất* | `Element.Rank` | 3 |
| Hẹn ngày trong tương lai | *Áp dụng từ* | `effective_from` | 1 |
| Mô phỏng | Chọn một bảng lương, bấm *Mô phỏng* | Không lưu gì | 3 |
| So sánh trước và sau | Bảng chênh lệch theo khoản, theo người | Không lưu gì | 3 |

Không thao tác nào cần công thức, JSON hay mã nội bộ.

**Tạo quỹ đóng góp**

```
Tên              Quỹ hưu trí bổ sung  /  Supplementary pension fund
Căn cứ pháp lý   …
Cách tính        [Căn cứ × tỷ lệ            v]
Người lao động   2 %        Công ty  1 %
Căn cứ           [x] Lương đóng BHXH   Trần  [20] lần [Lương cơ sở v]   Sàn  —
Trừ trước thuế   [x]
Ai tham gia      Lần lượt từ trên xuống, dòng đầu khớp được dùng
                 1. Loại hợp đồng là Thử việc, Dịch vụ      → Không tham gia
                 2. Còn lại                                 → Tham gia
Áp dụng từ       01/01/2027
                 [Kiểm tra]  [Mô phỏng…]  [Gửi duyệt]
```

Hai điều form này phải nói thẳng với người dùng:

- **Hạch toán.** Quỹ mới đi vào `kind` chung cùng danh tính của nó ([D.9](#d9-hạch-toán)). Chưa có quy tắc tài khoản riêng thì theo quy tắc chung; chưa có cả hai thì bảng lương nằm ở "chờ hạch toán" như cơ chế hiện nay.
- **Báo cáo.** Quỹ mới có trên phiếu lương, bảng lương và export, nhưng **không** tự vào tờ khai nào. Kiểm tra sẽ cảnh báo "không báo cáo pháp định nào đọc quỹ này".

**Tạo khoản lương**

```
Tên             Phụ cấp ăn trưa
Cách tính       (•) Số tiền tháng, theo ngày công   ( ) Số tiền tháng, trả đủ
                ( ) Theo ngày có mặt   ( ) % lương   ( ) Nhập từng kỳ
Tính vào        [ ] Lương đóng BHXH  [ ] Đơn giá tăng ca  [x] Thu nhập chịu thuế
Ai được hưởng   Như bảng "Ai tham gia" ở trên
```

**Chính sách riêng của pháp nhân**

```
Tăng ca ngày thường    180 %     Luật: tối thiểu 150 %
Tăng ca ngày lễ        [250] %   ✕ Thấp hơn mức luật 300 % (Bộ luật Lao động, Điều 98)
```

### E.4 Vòng đời một thay đổi

| Trạng thái trong đề bài | Cách có được |
| --- | --- |
| Draft | `status = draft`; sửa thoải mái, không ảnh hưởng gì |
| Validation, Simulation | [Năm lớp kiểm](#kiểm-sau-khi-phân-giải) và tính thử; không ghi kết quả |
| Approval | `approved`: đóng băng nội dung |
| Scheduled, Active, Superseded | **Suy ra** từ ngày và các bản khác; không lưu |
| Rút lại, trở về kế thừa | `withdrawn`, `returned`; bảng lương đã chốt không đổi |

Không dùng `record` + `approval`: `record` buộc mỗi chứng từ thuộc một đơn vị ([issue #2](https://github.com/taoworklabs/mmerp/issues/2)), còn quy định pháp định thuộc cả tenant.

**Mô phỏng** trả về số người bị ảnh hưởng, chênh lệch theo khoản, danh sách từng người với "vì sao" trước và sau (từ trace). Cần `hrm.salary.view` và có audit như mọi lần đọc lương.

## F. Luồng tính lương

### F.1 Các bước

```mermaid
flowchart LR
  a["1. Tạo bảng lương<br/>kỳ, pay_date, loại"] --> b["2. readBasis<br/>nguồn không nhạy cảm, phân giải chính sách,<br/>jurisdiction, hash"]
  b --> c["3. payInputs<br/>giải mã hợp đồng, facts,<br/>khoản nhập"]
  c --> d["4. pay.Compute(policy, batch)<br/>thuần"]
  d --> e["5. pay.Check<br/>bất biến"]
  e --> f["6. Lưu<br/>items, trace, policy"]
  f --> g["7. Duyệt, kiểm lại hash,<br/>khóa kỳ, posting"]
```

Bước 1, 2, 3, 6, 7 đã có; bước 4 tách từ `calcPayroll`; bước 5 là mới.

### F.2 Bên trong engine

| Pha | Việc | Đọc |
| --- | --- | --- |
| 1 | Khoản thu nhập: theo công, tăng ca, thưởng, điều chỉnh | Đầu vào |
| 2 | Căn cứ theo tag | Pha 1, hợp đồng |
| 3 | Đóng góp | Pha 2, facts |
| 4 | Thu nhập chịu thuế và tính thuế | Pha 1, 3 |
| 5 | Thuế | Pha 4, lũy kế |
| 6 | Khấu trừ sau thuế | Pha 1–5 |
| 7 | `net`, `cost` | Engine cộng theo `class` |

Trong một pha, các khoản xếp theo `Base`. Mỗi khoản đi qua: `Who` → `Base` → phần đã ghi nhận trước trong cửa sổ, nếu dòng khai lũy kế → phương pháp → làm tròn → trừ phần đã khấu trừ. Tính theo cả lô chứ không từng người, vì chế độ làm tròn `total` phân bổ phần dư giữa nhiều người.

### F.3 Lỗi

| Loại | Xử lý |
| --- | --- |
| Thiếu bảng công, tham số, dữ kiện bắt buộc | Từ chối trước khi tạo job, nêu tên thứ thiếu (như `legal_param_missing`) |
| Dữ liệu lạ nhưng tính được | `warnings` trên dòng, như hiện nay |
| Vi phạm bất biến | Job hỏng, không lưu gì: đây là lỗi lập trình |
| Nguồn đổi sau khi tính | `inputs_hash` khác, từ chối gửi duyệt và chốt |

### F.4 Trace và ảnh chụp

Trace có cấu trúc, dịch khi hiển thị:

```json
{ "item": "vn.si", "why": "covered", "rule": 5, "method": "rate_share", "base": "60000000", "cap": "50600000",
  "rate": "0.08", "result": "4048000",
  "params": ["si_employee@2026-01-01", "base_salary@2026-07-01", "insurance_cap_multiplier@2026-01-01"] }
```

Ví dụ dùng mức 07/2026: lương 60.000.000 đ, trần 20 × 2.530.000 = 50.600.000 đ, 8% là 4.048.000 đ.

| Câu hỏi | Trả lời từ |
| --- | --- |
| Vì sao có khoản này, vì sao đủ điều kiện | `why` và dòng điều kiện đã khớp |
| Jurisdiction, phiên bản nào | `payrolls.policy` |
| Đầu vào nào | `input` (đã lưu hôm nay) |
| Công thức, bậc, ngưỡng, làm tròn | Bước trace |
| Vì sao khác tháng trước | So hai bộ `items` và `trace` khi mở, không lưu |
| Ai đổi cấu hình | Nguồn gắn trên từng object trong `payrolls.policy` |

#### Ảnh chụp chính sách

`payrolls.policy` là một tài liệu bất biến:

| Trường | Nghĩa |
| --- | --- |
| `schema` | Phiên bản hình dạng của chính ảnh chụp. Bản mới đọc được mọi bản cũ; không viết lại dòng cũ |
| `engine_version` | Số nguyên, tăng khi *kết quả* của engine có thể đổi với cùng đầu vào |
| `bundle` | Nhà phát hành, quốc gia, `revision`, dấu vân tay nội dung |
| `resolved_digest` | Dấu vân tay của chính sách đã phân giải; hai bảng lương cùng dấu là cùng quy định |
| `resolved` | Các `Element` và tham số đã phân giải, mỗi giá trị kèm nguồn |
| `calendar`, `rounding`, `jurisdiction` | Phần còn lại của đầu vào chung |

Không có số tiền của cá nhân nên không mã hóa; ước tính vài chục KB mỗi bảng lương. Bảng lương chốt trước PR 2 không có ảnh chụp: vẫn mở, in, export được, và ghi rõ "chưa lưu quy định đã dùng".

**Dung lượng** (ước tính, chưa đo): khoảng 20 bước × 150 byte = 3 KB mỗi người mỗi kỳ. 500 người × 12 tháng ≈ 18 MB/năm. Dữ liệu đã mã hóa thì Postgres không nén được nữa; nếu cần, nén trước khi mã hóa. Mở bảng lương vốn đã giải mã mọi dòng; trace chỉ gửi ra khi người dùng mở một ô.

#### Giải thích và chạy lại là hai lời hứa khác nhau

| | Giải thích lịch sử | Chạy lại lịch sử |
| --- | --- | --- |
| Câu hỏi | "Vì sao tháng đó trừ 1.600.000?" | "Chạy lại có ra đúng 1.600.000 không?" |
| Cần | Đầu vào, `items`, trace, ảnh chụp | Thêm đúng thuật toán lúc đó |
| Hứa đến đâu | **Mãi mãi**, với mọi bảng lương có ảnh chụp | **Chỉ khi `engine_version` còn bằng nhau** |

Giữ mọi thuật toán cũ trong binary để chạy lại chính xác sẽ biến mỗi lỗi đã sửa thành code phải bảo trì vĩnh viễn, nên hệ thống không hứa điều đó. Nó hứa không bao giờ *nhầm* hai thứ: tính lại bằng engine khác phiên bản luôn ghi "tính lại bằng engine 4, bảng lương gốc dùng engine 3".

**Khi sửa lỗi engine:**

1. Sửa phương pháp, tăng `engine_version`, thêm một dòng vào danh sách thay đổi trong code: số phiên bản, sửa gì, ảnh hưởng phương pháp nào.
2. Test khóa dấu vân tay của kết quả các ca mẫu. Kết quả đổi mà `engine_version` không tăng thì test hỏng, nên không thể quên.
3. Bảng lương nháp thành "nguồn đã đổi", vì `engine_version` nằm trong `inputs_hash`. Bảng đã chốt không đổi.
4. Kỳ đã chốt bị ảnh hưởng đi qua [hồi tố](#f5-sửa-sai-và-hồi-tố), với nguyên nhân ghi là *sửa lỗi engine*, tách khỏi *đổi quy định*.

Luật đổi cách tính **không** phải sửa lỗi: đó là phương pháp mới với tên mới, và phương pháp cũ ở lại cho các kỳ trước.

### F.5 Sửa sai và hồi tố

Kỳ chưa trả, chưa kê khai: hủy bảng lương, sửa, tính lại, như hiện nay. Phần dưới dành cho kỳ đã trả.

Hiện `SaveLegalParam` từ chối mọi thay đổi chạm kỳ đã chốt (`legal_params.go:91`, `checkPayrollPeriods`), nên luật hồi tố không nhập được. Khi bảng lương đã giữ chính sách của chính nó, việc chặn này không còn bảo vệ gì với *chính sách*. Hợp đồng, bảng công, đơn từ vẫn bị chặn như cũ.

#### Ba số khác nhau

| Số | Nghĩa | Nguồn |
| --- | --- | --- |
| **Entitled** (đáng hưởng) | Tính lại kỳ *p* bằng đầu vào đã chụp và chính sách hiện hành cho kỳ đó | Engine |
| **Recognized** (đã ghi nhận) | Đã chốt ở kỳ *p*, cộng mọi điều chỉnh **đã chốt** có kỳ gốc *p* | Bảng lương `posted` |
| **Paid** (đã trả) | Tiền thật sự đã đến người lao động | Sổ thanh toán, chưa có |

```
adjustment(e, p, i) = entitled(e, p, i) − recognized(e, p, i)      theo từng khoản
outstanding(e, r)   = recognized_net(e, r) − paid(e, r)             theo net của một bảng lương
```

Hai phép trừ trả lời hai câu hỏi và **không bao giờ gộp**: *tính đúng chưa* và *trả đủ chưa*. Chuyển khoản hỏng không sinh ra điều chỉnh; luật hồi tố không sinh ra nợ cho tới khi điều chỉnh được chốt.

Vì `adjustment` so hai trạng thái thay vì cộng dồn từng lần đổi: chạy lại sau khi chốt cho 0; nhiều lần cập nhật liên tiếp tự đúng; rút lại luật cho số ngược dấu; hủy bảng lương chứa điều chỉnh làm `recognized` giảm và đề xuất hiện lại.

Ví dụ: một khoản đã chốt 1.600.000 đ. Lần 1 luật hồi tố nâng lên 1.700.000 đ, đề xuất +100.000, đã chốt. Lần 2 sửa thành 1.650.000 đ: 1.650.000 − (1.600.000 + 100.000) = **−50.000**.

#### Thanh toán

mmerp chưa ghi nhận việc trả lương, nên hôm nay `paid` là **không biết**, không phải 0 và cũng không phải "đã trả đủ". Màn hình không hiện số còn nợ cho tới khi có sổ thanh toán. Khi xây, mỗi dòng là một lần chuyển tiền, chỉ thêm:

| Trạng thái | Tính vào `paid` | Ghi chú |
| --- | --- | --- |
| `pending` | Không; hiện riêng là "đang chuyển" | Trừ khỏi số được phép chuyển tiếp, để không trả hai lần |
| `settled` | Có, đúng số đã đến | **Trả một phần**: phần còn lại tự là `outstanding` |
| `failed` | Không | Số tiền trở lại "được phép chuyển" |
| `reversed` | Dòng âm, trỏ về lần chuyển gốc | Ngân hàng hoàn tiền; không sửa dòng cũ |

`outstanding` âm là trả thừa: thu hồi là quyết định của người dùng, không tự trừ kỳ sau.

#### Đề xuất đang chờ và chốt đồng thời

- `recognized` chỉ gồm điều chỉnh đã chốt. Điều chỉnh đang nằm trong bảng lương nháp hoặc chờ duyệt là **đang giữ**: hiện riêng, và số có thể đề xuất thêm = `adjustment` − đang giữ.
- Mỗi đề xuất lưu `entitled_digest` và `recognized_digest`, dấu vân tay của hai vế lúc nó được tạo.
- **Kiểm lại khi chốt.** Bên trong giao dịch chốt, dưới khóa `payroll_locks FOR UPDATE` của pháp nhân, hệ thống tính lại hai vế cho từng điều chỉnh. Lệch dấu thì từ chối cả bảng lương (`adjustment_stale`, nêu người, kỳ, khoản), buộc tính lại. Không tự sửa số, vì người duyệt đã duyệt con số cũ.
- **Hai bảng lương chốt cùng lúc**: khóa pháp nhân xếp hàng chúng; cái sau thấy `recognized` mới và bị từ chối. Hai pháp nhân không tranh nhau, vì điều chỉnh luôn thuộc pháp nhân của kỳ gốc.

#### Các quy tắc còn lại

| Vấn đề | Cách xử lý |
| --- | --- |
| Đề xuất trùng khi hai người cùng chạy | Chỉ mục duy nhất trên `(employee_id, source_period_id, item)` cho đề xuất đang mở; chạy lại thì thay nội dung đề xuất cũ |
| Người dùng từ chối | `dismissed`, kèm lý do và `entitled_digest`. Chỉ hiện lại khi `entitled` đổi |
| Truy vết | `cause`: danh sách object có dấu vân tay khác giữa ảnh chụp và hiện hành, kèm bundle hoặc thay đổi gây ra |
| Engine đã đổi từ lúc chốt | Tính lại thêm một lần với chính sách *cũ* làm đối chứng. Lệch với số đã chốt là phần do engine, ghi thành nguyên nhân riêng. Lệch mà `engine_version` vẫn bằng nhau là lỗi: dừng, không đề xuất |
| Lũy kế năm | Tính lại các kỳ theo thứ tự thời gian, kỳ sau đọc `entitled` của kỳ trước |
| Làm tròn theo tổng | Tính lại cả bảng lương, không từng người |
| Điều chỉnh tay cùng kỳ gốc | Có `item` thì tính vào `recognized`. Không có thì cảnh báo để người dùng tự đối chiếu |
| Bảng lương chốt trước khi có ảnh chụp | Không tính được tự động; chỉ báo kỳ bị chạm |

`Retro` của mỗi khoản quyết định chênh lệch thành gì:

| `Retro` | Nghĩa | VN, đề xuất |
| --- | --- | --- |
| `recompute` | Thành khoản điều chỉnh của chính nó | Khoản lương |
| `at_payment` | Không tính lại; phần tiền tăng thêm chịu thuế ở kỳ trả | Thuế TNCN |
| `report_only` | Chỉ liệt kê để làm hồ sơ, không tự trừ | Bảo hiểm: truy đóng là thủ tục riêng |

Hệ thống đề xuất, người có quyền duyệt, bảng lương mở mới mang khoản đó. Không bước nào tự ghi vào lương.

## G. So sánh phương án

### G.1 Ba kiến trúc

Bối cảnh: hơn 95% commit do một người (251/261), repo mười một tuần tuổi, chạy on-premise, một binary.

| Tiêu chí | 1. Module cứng theo nước | 2. Engine metadata toàn phần | 3. **Lai: từ vựng trong code, chính sách trong dữ liệu** |
| --- | --- | --- | --- |
| Đổi số | Phát hành | Dữ liệu | Dữ liệu |
| Đổi quỹ, điều kiện | Phát hành | Dữ liệu | Dữ liệu |
| Thuật toán mới | Go + test | Công thức do người dùng viết | Go + test |
| Tính đúng | Cao | Tùy người cấu hình | Cao: tập đóng, kiểm được |
| Giải thích | Tự viết | Có, khó đọc | Dòng điều kiện + phương pháp |
| Chi phí đầu | Thấp | Rất cao: ngôn ngữ, editor, debugger | Vừa |
| Rủi ro chính | Trùng lặp | Xây một ngôn ngữ lập trình tồi | Từ vựng phình dần thành phương án 2 |

Rủi ro cuối cần kỷ luật: **thêm một trường hay phương pháp chỉ khi một quy tắc luật có thật cần nó**, và không thêm `or`, biểu thức, hay quy tắc gọi quy tắc. Cần "hoặc" thì thêm một dòng.

### G.2 Cấu hình hay code

| Nhóm bạn nêu | Kết luận | Vì sao |
| --- | --- | --- |
| Tax schemes, contribution schemes, bases, brackets, rates, caps, floors | **Dữ liệu** | Chọn từ tập đóng |
| Eligibility rules, decision tables | **Dữ liệu**, bảng một tầng | Kiểm được, giải thích bằng một dòng |
| Effective dates, recognition rules, rounding policies | **Dữ liệu** | Enum + ngày |
| Company policies | **Dữ liệu**, bảng quan hệ | Có ràng buộc và tham chiếu |
| Employment-specific policies | **Hợp đồng**, không phải chính sách | Đã có chứng từ, duyệt, ngày hiệu lực |
| Calculation methods | **Chọn** bằng dữ liệu, **định nghĩa** bằng code | Đổi nghĩa của phương pháp là đổi mọi bảng lương dùng nó |
| Dependency, accumulation, proration, rounding | **Dữ liệu**, mỗi thứ một trường riêng | [D.3](#d3-policy-có-kiểu) |
| Restricted formulas | **Chưa** | [ADR-3](#adr-3-không-có-ngôn-ngữ-công-thức) |
| Statutory reports, integration adapters | **Code** | Mẫu biểu có cấu trúc và nghĩa riêng |
| Migration và upgrade của localization | **Không cần tồn tại** | Hai lớp tách nhau |

### G.3 Stress test

Trạng thái sau đợt 3; "Đợt 4" ghi rõ khi cần thêm. **Cột "lịch sử" luôn là "Không"** với bảng lương đã chốt, vì nó giữ chính sách của chính nó; điều đáng ghi là phần phải xem lại.

| Thay đổi nghiệp vụ | Qua UI | Sửa cấu hình | Sửa Go | DB migration | Rebuild/deploy | Ảnh hưởng payroll lịch sử |
| --- | --- | --- | --- | --- | --- | --- |
| Đổi tax rate | Có | Có | Không | Không | Không | Không. Nếu hồi tố: đề xuất chênh lệch |
| Đổi số bậc thuế | Có | Có | Không | Không | Không | Như trên |
| Đổi mức giảm trừ | Có | Có | Không | Không | Không | Như trên |
| Thêm contribution scheme | Có, nếu phương pháp đã có | Có | Không; **có** nếu phải vào tờ khai | Không | Không, trừ khi phải vào tờ khai | Không |
| Thêm payroll component | Có | Có | Không | Không | Không | Không |
| Đổi điều kiện tham gia bảo hiểm | Có, nếu dùng trường đã có | Có | Chỉ khi cần trường mới | Không; fact mới không cần cột | Chỉ khi cần trường mới | Không |
| Đổi công thức overtime | Hệ số, căn cứ: có | Có | **Có** nếu đổi cách dựng đơn giá giờ | Không | Khi sửa Go | Không |
| Đổi khấu trừ sau nghỉ việc | Có | Có | Không, nếu vẫn là tỷ lệ hoặc lũy tiến | Không | Không; **có** nếu mẫu tờ khai đổi theo | Không |
| Đổi thời điểm ghi nhận thuế | Có, giữa hai mốc đã có | Có | Có nếu là mốc mới (ví dụ ngày trả thực tế) | Có nếu mốc mới cần cột | Khi sửa Go | Không. Kỳ chuyển tiếp phải xem tay: thu nhập có thể bị kê hai lần hoặc bỏ sót |
| Thêm loại định danh pháp định | Đợt 4: có (tên, mẫu kiểm) | Có | Chỉ khi có số kiểm tra hoặc vào báo cáo | Một lần, để tạo `employee_identifiers` | Lần đầu | Không |
| Phương pháp tính thuế hoàn toàn mới | Không | Có, để dùng nó | **Có** | Không | **Có** | Không: tên mới |
| Thêm nước có quy định tương tự | Có, xem [G.5](#g5-acceptance-test-nước-mới-không-có-mã-nguồn) | Bundle mới | Không để tính lương; **có** cho tờ khai, phép và trợ cấp tự động, ngôn ngữ mới | Lần đầu (đợt 4) | Chỉ khi cần phần Go | Không |
| Thêm nước có thuật toán đặc thù | Không | Bundle mới | **Có**: phương pháp + như trên | Có thể | **Có** | Không |
| Thêm thuế bang, địa phương | Bang thứ hai trở đi: có, nếu phương pháp đã có | Có | **Có** lần đầu: nhiều nơi làm trong một kỳ | **Có** lần đầu | **Có** lần đầu | Không |
| Hai pháp nhân cùng nước, khác chính sách | Có | Có, theo pháp nhân | Không | Không | Không | Không |
| Nâng cấp khi khách đã tùy chỉnh | Có: xử lý từng xung đột | Duyệt bundle | Không | Không | Không nếu nhập file; có nếu đi cùng bản mmerp | Không. Bảng lương nháp phải tính lại |

Đọc bảng này: **mười một tình huống có đường đi không cần lập trình viên** trong từ vựng sẵn có; nước tương tự là tình huống thứ mười hai, sau đợt 4 và không kể tờ khai. Bốn tình huống còn lại cần code ít nhất một lần.

### G.4 Khoản lương khó

Giả định đợt 2 và 3 đã xong. Mỗi dòng cho thấy sáu mối quan tâm nằm ở đâu.

| Tình huống | Who | Base | Phương pháp | Khác | Cần lập trình viên? |
| --- | --- | --- | --- | --- | --- |
| Chuyên cần: nghỉ 0 ngày 500.000, dưới 1 ngày 250.000, còn lại 0 | Ba dòng theo `unpaid_days` | — | `fixed` | — | Không. **Có** nếu xét đi muộn: lương không đọc lượt chấm |
| Thưởng thâm niên: % lương theo số năm | `seniority_months` ≥ 12 | Lương | `table_rate` | Nhập đợt thưởng hoặc theo tháng | Không |
| Hoa hồng bậc thang | Theo `job_title` | `entered`: doanh số nhập hoặc import | `brackets` | `Window` = năm nếu bậc theo doanh số năm | Không. **Có** nếu lấy doanh số tự động từ `sales` |
| Ăn trưa theo ngày làm thực tế | Mọi người | `worked_days` | `per_unit` | — | Không. `worked_days` khác `paid_days`: ngày phép không tính |
| Phụ cấp theo bậc và địa điểm | Dòng theo `job_title` và `site` | — | `fixed` | `Prorate` = ngày công | Không, nếu "bậc" là chức danh. **Có** nếu cần bậc lương: mmerp chưa có khái niệm này |
| 10 % của vài khoản đã chọn | Mọi người | Danh sách `ID` | `rate` | Xếp sau các khoản đó | Không |
| Khấu trừ dựa trên khoản đã tính | Mọi người | `ID` của khoản kia, hoặc `net` trước khấu trừ | `rate` | Pha sau thuế nếu đọc `net` | Không; vòng bị từ chối khi lưu |

**Chỗ mô hình dừng lại**, có chủ ý:

- Nhân hai số lượng: `doanh số × hệ số KPI × tỷ lệ`.
- So hai khoản rồi lấy số lớn hơn: `max(lương sản phẩm, lương tối thiểu)`.
- Tra bảng theo hai khoảng cùng lúc. Danh sách rời rạc thì viết thành nhiều dòng được; hai dải số liên tục thì số dòng bùng nổ.

Có hai lối đi khi gặp chúng: tính ngoài rồi nhập kết quả bằng khoản `entered`, hoặc thêm một phương pháp có test.

**Thêm formula engine sau này có phải đổi mô hình không? Không.** Công thức là phương pháp `formula`, `Args` là biểu thức, và nó chỉ đọc được thứ `Base` đã khai:

```json
{ "id": "x.kpi_bonus", "base": { "inputs": { "sales": "entered:sales", "kpi": "entered:kpi" } },
  "who": [ { "id": "default", "when": [], "coverage": "covered", "method": "formula", "args": { "expr": "sales * kpi * 0.02" } } ] }
```

Vì điều kiện, phụ thuộc, lũy kế, prorate và làm tròn không nằm trong phương pháp, chúng chạy y như cũ: thứ tự, phát hiện vòng, trace, ảnh chụp, mô phỏng, so sánh ba chiều. Phần thêm là bộ đọc biểu thức, kiểm kiểu và editor. Không bảng nào đổi. `Base.inputs` là trường duy nhất phải có thêm, và nó là tùy chọn.

### G.5 Acceptance test: nước mới, không có mã nguồn

**Đề bài.** Một đối tác triển khai chỉ có image mmerp và tài liệu. Nước "Xland" (`xx`): 4 bậc thuế quốc gia, 3 quỹ hai bên cùng đóng, 1 quỹ chỉ công ty đóng, tỷ lệ theo tuổi, giảm trừ người phụ thuộc, năm tài chính từ tháng 4, trả lương hai tuần một lần, thuế quốc gia và địa phương, luật đổi giữa năm.

#### Kết luận trước

| Thời điểm | Đối tác làm được gì |
| --- | --- |
| Hôm nay | Không thể. Quỹ, thuế, tiền tệ và kỳ tháng đều nằm trong code |
| Sau đợt 3 | Chưa: chưa chọn được quốc gia khác. Engine đã tính được Xland bản *tháng*, trong test. Khách ở Việt Nam đã tự cấu hình được |
| Sau đợt 4 | **Tính lương đúng đề bài, không viết Go, không migration, không deploy riêng** |
| Chưa có trong lộ trình | Tờ khai pháp định, phép và trợ cấp thôi việc tự tính, giao diện tiếng Xland |

Nói thẳng: kiến trúc cho đối tác *tính lương* đúng, chưa cho họ *tuân thủ trọn vẹn*. Phần còn thiếu lớn nhất là tờ khai.

#### Từng bước, sau đợt 4

| # | Việc | Bằng cách | Ghi chú |
| --- | --- | --- | --- |
| 1 | Dựng một tenant thử | Cài image | Một cơ sở dữ liệu riêng, không đụng khách |
| 2 | Tạo pháp nhân, chọn quốc gia `xx`, tiền tệ, múi giờ | UI | `xx` chưa có gói Go nên dùng gói chung |
| 3 | Đặt năm tài chính bắt đầu 01/04 | UI | `Calendar`; `Window = fiscal_year` theo đó |
| 4 | Đặt kỳ lương hai tuần và ngày neo | UI | Năm có 26 hoặc 27 kỳ, đếm theo ngày trả |
| 5 | Khai cây jurisdiction: `xx`, `xx.north`; gán cho đơn vị | UI | Bảng `unit_jurisdictions` |
| 6 | Khai tag: `xx.insurable`, `xx.taxable` | UI | |
| 7 | Tạo 3 quỹ, tỷ lệ theo tuổi | UI | `table_rate` theo `age` |
| 8 | Tạo quỹ chỉ công ty đóng | UI | `rate_share`, phần nhân viên 0 |
| 9 | Tạo thuế quốc gia 4 bậc, giảm trừ người phụ thuộc | UI | `brackets`, `basis = annual` |
| 10 | Tạo thuế địa phương | UI | `rate`, jurisdiction `xx.north` |
| 11 | Khai thay đổi luật từ 01/10 | UI | Phiên bản thứ hai của object, cùng `ID` |
| 12 | Nhập ví dụ có đáp số từ cơ quan thuế | UI hoặc file | `examples` |
| 13 | Mô phỏng trên nhân viên mẫu, sửa đến khi khớp | UI | |
| 14 | **Xuất thành bundle** `acme.xx` | UI | Đây là gói localization để phân phối |
| 15 | Ở khách thật: cài file, xem khác biệt, duyệt | Import | Ví dụ tự chạy lại |
| 16 | Ánh xạ tài khoản cho từng quỹ | UI | `accounting.rules` theo `item` |
| 17 | Ngày lễ, loại nghỉ, cấp phép | UI hoặc import | Phép ở chế độ `manual` |
| 18 | Trợ cấp thôi việc | UI | Khoản `entered`, tính ngoài |
| 19 | Phiếu lương | Không cần làm | Sinh từ `items`; nhãn theo `Names` |
| 20 | Kê khai thuế, bảo hiểm | Export Excel | Điền tay vào mẫu của Xland. Tự động thì cần Go |

**Tính thử.** Người lao động 45 tuổi, 1 người phụ thuộc, lương 2.000,00 mỗi hai tuần. Luật giả định: hưu trí ở tuổi 45 là 6 % / 8 %, y tế 2 % / 2 %, thất nghiệp 1 % / 1 %, đào tạo 0,5 % công ty; giảm trừ năm 10.000 + 3.000 mỗi người phụ thuộc; bậc năm 5 % đến 10.000, 10 % đến 30.000, 20 % đến 60.000, 30 % phần trên; địa phương 1 %.

| Khoản | Cách tính | Số |
| --- | --- | --- |
| Người lao động đóng | 9 % × 2.000 | 180,00 |
| Thu nhập năm tính thuế | (2.000 − 180) × 26 − 13.000 | 34.320 |
| Thuế quốc gia | (500 + 2.000 + 20 % × 4.320) / 26 | 129,38 |
| Thuế địa phương | 1 % × 1.820 | 18,20 |
| **Net** | 2.000 − 180 − 129,38 − 18,20 | **1.672,42** |
| Chi phí công ty | 2.000 + 11,5 % × 2.000 | 2.230,00 |

Mọi dòng diễn đạt được bằng `Element`. Luật đổi hưu trí lên 7 % từ 01/10 thì kỳ có ngày trả 02/10 tự dùng tỷ lệ mới.

#### Đội mmerp phải làm gì trước, một lần cho mọi nước

| Việc | Go | Migration | Vì sao chưa có |
| --- | --- | --- | --- |
| Kỳ lương khác tháng | Có | Có | `MonthPeriod` trong bảng công, bảng lương, điều chỉnh; API nhận `YYYY-MM`; hợp đồng chỉ có lương tháng |
| Số lẻ tiền tệ | Có | Có | `platform.Round` coi đồng là đơn vị nhỏ nhất; frontend khai `VND` ở `shared/i18n/currency.ts` |
| Chọn quốc gia, gói chung | Có | Không | Mới có `vn` |
| Năm tài chính, `basis = annual` | Có | Không | |
| Lý do nghỉ việc chung | Có | Không | Danh mục hiện là Điều 34 |
| Định danh theo policy | Có | Có | Ba cột cố định |
| Xuất bundle, trình kiểm `policy check` trong image | Có | Không | Để đối tác tự kiểm mà không cần mã nguồn |

#### Giới hạn mà Xland làm lộ ra

1. **Luật đổi giữa một kỳ lương** chọn một phiên bản cho cả kỳ, theo ngày trả hoặc ngày cuối kỳ. Nước bắt chia kỳ theo ngày cần engine tính theo đoạn.
2. **Trần đóng theo tháng với kỳ hai tuần** cần `Window = month` và cách gán kỳ vắt qua hai tháng vào tháng nào. Đề xuất theo ngày trả.
3. **Làm ở hai địa phương trong một kỳ** chưa chia được; lấy đơn vị cuối kỳ, như quy tắc hiện nay.
4. **Năm phép** vẫn là năm dương lịch, dù năm tài chính bắt đầu tháng 4.
5. **Ngôn ngữ**: nhãn của khoản có thể bằng tiếng Xland, khung giao diện thì chỉ `vi`, `en`.
6. **Tờ khai**: khả năng tương lai là mẫu biểu dạng dữ liệu, như `accounting` đã làm với B01, B02. Chỉ nên làm khi có đối tác thật, vì mẫu biểu các nước rất khác nhau.

#### Thành test tự động

Bundle Xland nằm trong `testdata/`, và test không dùng gói Go nào của localisation. Từ PR 1, bản tháng, không số lẻ chạy thẳng trên engine. Bản đầy đủ chạy **chỉ qua API**, đi đúng các bước trên, và là điều kiện hoàn thành đợt 4. Mỗi khi ai đó phải sửa Go để test này chạy, đó là dấu hiệu lõi đang mất tính trung lập.

## H. Lộ trình

Đợt 1 là ba PR review độc lập, **phát hành cùng một lần**. Sửa ngày trả lương và các quy tắc phụ thuộc nó là việc sau.

### Vì sao ba PR tách được, và chỗ phải giữ

| | PR 1 | PR 2 | PR 3 |
| --- | --- | --- | --- |
| Đổi | Code tính | Cách lưu | Cách sửa |
| Hoàn tác | `git revert` | Khó, sau khi đã chốt bảng lương định dạng mới | `git revert` |
| Merge riêng có an toàn | Có | Có, với điều kiện dưới | Có |

Không có lý do kỹ thuật nào buộc gộp. Hai phụ thuộc cần kiểm soát:

1. **Frontend sinh kiểu từ OpenAPI**, nên đổi `items` ở API thì giao diện phải đổi cùng PR để biên dịch được. PR 2 sửa `PayrollTable`, `PayrollPage`, `PayslipPage` vừa đủ để hiện *đúng những cột đang có*; không thêm màn hình.
2. **Giữa PR 2 và PR 3**, số liệu đã nằm trong `policy_changes` mà chưa có quy trình duyệt. PR 2 giữ nguyên `/hrm/legal-params` và màn hình cũ, ghi xuống bảng mới. Chức năng không mất, nhưng nguyên tắc hai người chưa có hiệu lực. Vì vậy **không phát hành bản nào nằm giữa PR 2 và PR 3**.

Phát hành chung cũng để bảng lương nháp chỉ phải tính lại một lần.

### PR 1. Engine, kiểu chính sách, bundle Việt Nam

`refactor(hrm): compute payroll from typed policy data`

- `hrm/pay`: kiểu `Bundle`, `Element`, `Param`; đọc nghiêm ngặt; phân giải theo kỳ và jurisdiction; tính theo pha; hai phương pháp `rate_share`, `brackets`; ma trận khả năng.
- `hrm/localisation/vn`: `bundle.json` mô tả đúng cách tính hôm nay (BHXH, BHYT, BHTN, công đoàn, thuế TNCN); phần thu nhập, tăng ca, trợ cấp vẫn là Go.
- Bảng lương thật chạy qua engine mới. Số liệu vẫn đọc từ `hrm.legal_params`.
- Hàm tính cũ ở lại trong file `_test.go` làm đối chứng, đến khi N1–N3 chủ động đổi quy tắc.

**Definition of Done**

| Điều kiện | Kiểm bằng |
| --- | --- |
| Schema, API công khai, giao diện không đổi | `migrations/`, `api/openapi.json`, `web/` không có khác biệt sau `make gen` |
| Kết quả không đổi | 30 ca mẫu và mọi test sẵn có, không sửa số mong đợi nào |
| Đối chứng với hàm cũ | Đầu vào sinh ngẫu nhiên, cả hai chế độ làm tròn, tham số cũng sinh ngẫu nhiên |
| Giá trị biên | Ngay dưới, đúng, ngay trên: trần, sàn, 14 ngày, từng bậc thuế; số 0; điều chỉnh âm; làm tròn nửa đơn vị |
| Tất định | Chạy lặp và chạy song song cho cùng kết quả |
| Lõi không biết quốc gia | Test quét mã nguồn `pay`; luật `depguard`, có ca vi phạm |
| Định dạng lưu và `inputs_hash` không đổi | Test khóa |
| Xland | Bản tháng, không số lẻ, chạy **chỉ bằng bundle**, không đăng ký phương pháp nào. Singapore thêm một phương pháp trong test |

### PR 2. Lưu trữ

`feat(hrm)!: store payroll results as items with the policy used`

- `items` thay các trường theo quỹ: lưu trữ, API, export, in, hạch toán, báo cáo; đọc được dòng định dạng cũ.
- `policy_bundles`, `policy_changes`, `payrolls.policy`; chuyển `legal_params` [theo bằng chứng](#kế-thừa-ghi-đè-và-không-rõ-nguồn). `legal_params` ngừng đọc nhưng chưa xóa, theo expand/contract.
- Ảnh chụp với `schema`, `engine_version`, danh tính và dấu vân tay của bundle, `resolved_digest`; test khóa `engine_version`.
- Phân giải theo ngày thật của kỳ: [tình huống chưa hỗ trợ](#b7-tình-huống-chưa-hỗ-trợ) bắt đầu bị chặn.
- `kind` hạch toán và mọi báo cáo ra đúng như trước.

**Cổng:** nâng cấp thử trên cơ sở dữ liệu có đủ: tham số khách sửa, sửa trùng bản gốc, sửa bằng SQL, bảng lương đã chốt, nháp, chờ duyệt.

### PR 3. Cấu hình

`feat(hrm): edit statutory policy with approval`

- `/hrm/policy` thay `/hrm/legal-params`; màn hình "Quy định & mức đóng": ô nhập theo kiểu, dòng thời gian, nguồn của từng giá trị, danh sách `legacy_unknown`.
- `statutory_update` và `bundle_correction`: soạn, duyệt bởi người khác, rút lại.
- `policy_reviews`: duyệt, hoãn có hạn bundle đã cài; chặn gửi duyệt bảng lương theo [ba điều kiện](#bốn-ngày-khác-nhau).

So sánh ba chiều đầy đủ chưa nằm ở đây: mới có một bundle. Nó phải xong (C3) **trước khi phát hành bundle thứ hai**. PR 3 mới giữ an toàn: bundle mới đụng vào giá trị khách đang ghi đè thì chưa duyệt được cho đến khi khách xử lý từng giá trị.

### Rủi ro

| Rủi ro | Xử lý |
| --- | --- |
| `inputs_hash` đổi ở PR 2: bảng lương nháp và **đang chờ duyệt** phải tính lại, gửi lại | Ghi chú phát hành: nên chốt lương trước khi nâng cấp |
| Sau khi có bảng lương chốt ở định dạng mới, bản mmerp cũ không đọc được | Quay lại phải khôi phục từ sao lưu; vì vậy PR 2 có cổng nâng cấp thử |
| API đổi không tương thích ở PR 2 | Chưa có API key hay bên thứ ba nào; chỉ frontend dùng |

### Việc sau

Mỗi dòng một PR.

#### Đợt 2. Đúng luật Việt Nam

| Việc | Nội dung | Sửa |
| --- | --- | --- |
| N1 | **Đã xây**, xem [products/hrm.md](../products/hrm.md#pay-date). Ngày trả lương `pay_date`, `Recognition`; quý kê khai theo ngày ghi nhận. Dòng cũ nhận `period_end` | V1 |
| N2 | **Diện tham gia và căn cứ đóng**: tính chất hợp đồng, điều kiện bảo hiểm, tách TNLĐ-BNN **đã xây**, xem [products/hrm.md](../products/hrm.md#who-joins-which-fund). Còn lại: mức TNLĐ-BNN theo pháp nhân (N2e), sàn căn cứ (N2f) | V3, V4, V6 |
| N3 | **Phân loại thuế và cách khấu trừ**: `employee_facts`, khấu trừ 10% và 20%, trả sau nghỉ việc. Cần N1. Phần engine, dữ kiện theo ngày trả, cộng dồn giữa các lần trả, nơi tính giảm trừ và báo cáo theo diện tính thuế **đã xây**, xem [products/hrm.md](../products/hrm.md#payments-that-add-up); bundle Việt Nam chưa dùng tới | V2, V3 |
| N8 | **Nhiều lần trả**: đợt trả ngoài kỳ. Cộng dồn thu nhập và giảm trừ theo kỳ tính thuế đã xây trong N3 | V2, thưởng, [giới hạn của N1](#giới-hạn-còn-lại-sau-n1) |
| N4 | **Nhiều việc làm**: `persons`, việc làm song song, ưu tiên hợp đồng, trả thay bảo hiểm | V5 |
| N10 | **Số dư đầu kỳ của lương** ([dưới đây](#n10-số-dư-đầu-kỳ-của-lương)). Cần N8 | Bắt đầu dùng giữa năm |
| N11 | **Lịch trả lương**: nguồn xác định kỳ và ngày trả dự kiến; suy từ kỳ trước chỉ còn là phương án dự phòng | N1 |
| N5 | Khoản lương là `Element`: `fixed`, `per_unit`, `rate`, `table_rate`, thứ tự theo `Base`; khoản nhập theo kỳ | V8 |
| N6 | `item` trong `posting.lines` và `accounting.rules`, ngưỡng riêng tư theo `item` | [D.9](#d9-hạch-toán) |
| N7 | Trace từng bước và ngăn "Vì sao có số này" | V7 |
| N9 | Vùng lương theo đơn vị | [B.5](#b5-jurisdiction) |
| T1 | Chuyển phép, trợ cấp, báo cáo, lý do nghỉ việc vào `vn` | Chỉ di chuyển file; làm lúc nào cũng được |

##### Ghi chú cho N2: năm trách nhiệm tách nhau

| Phần | Trách nhiệm |
| --- | --- |
| **Question** | Thu thập thông tin mà dữ liệu không cho biết |
| **Fact** | Lưu dữ kiện: ai xác nhận, căn cứ, từ kỳ nào |
| **Classification** | Xác định diện áp dụng từ dữ kiện |
| **Eligibility** | Xác định nghĩa vụ của từng quỹ |
| **Calculation** | Tính số tiền |

Đến bundle `2026-12.5`, `Question` làm thêm một việc tạm: `unserved_from` và `months` của lựa chọn nói khi nào mức thường không đúng. Từ `2026-12.6`, phân loại `vn.oa_class` của pháp nhân làm việc đó và bundle phát hành không dùng hai thuộc tính này nữa; engine vẫn đọc được chúng, vì bundle cũ có thể còn đang dùng. `Question` không được thành một rule engine thứ hai: không thêm điều kiện, phép so sánh hay mức tiền vào đó.

#### Đợt 3. Tự cấu hình

C1 mô phỏng và so sánh · C2 sửa `Element`: điều kiện, ưu tiên, quỹ mới; chính sách công ty và ngoại lệ · C3 cài bundle từ file, `examples`, duyệt, so sánh ba chiều · C4 nhắc trước ngày hiệu lực, cảnh báo quá `covers_until` · C5 luật hồi tố và đề xuất chênh lệch.

C1 đứng trước C2, theo D8.

#### Đợt 4. Sẵn sàng cho đối tác

Làm khi có nước thứ hai hoặc đối tác thật: chọn quốc gia và gói chung · số lẻ tiền tệ ([issue #7](https://github.com/taoworklabs/mmerp/issues/7)) · kỳ lương khác tháng, lương giờ · năm tài chính, `basis = annual` · định danh theo policy · lý do nghỉ việc chung · xuất bundle và `policy check`. **Hoàn thành khi test Xland đầy đủ chạy qua.**

#### Tránh đến khi có bằng chứng

Công thức, quy tắc nhiều tầng, marketplace và chữ ký bundle, dimension hạch toán, tờ khai dạng dữ liệu, bảng lũy kế, scope nhóm nhân viên, tách module payroll, shadow payroll, net sang gross, trả lương qua ngân hàng.

#### Giới hạn còn lại sau N1

| Giới hạn | Hiện nay | Xử lý ở |
| --- | --- | --- |
| Hai kỳ trả trong một tháng: mỗi bảng lương trừ đủ giảm trừ, thuế có thể khấu trừ thiếu | Cảnh báo `paid_same_month`; hết khi bundle có quy tắc cộng dồn | N3 |
| Bắt đầu dùng giữa chừng và trả vào tháng sau: không lập được tờ khai quý đầu | Từ chối, nêu tháng thiếu | N10 |
| Ngày trả gợi ý theo bảng lương trước | Người dùng sửa được | N11 |

**Không suy ra số tháng được giảm trừ từ số lần trả lương.** Thời gian làm việc, kỳ lương, ngày trả, kỳ tính thuế và quyền được giảm trừ là năm khái niệm riêng. Quyết toán năm theo đúng nguyên tắc này: người ủy quyền được đủ 12 tháng cho bản thân dù làm chưa đủ năm hay năm có 11 lần trả, xem [products/hrm.md](../products/hrm.md#reports).

N3 thiết kế cho N8 từ đầu: giảm trừ thuộc về *người nộp thuế trong một kỳ tính thuế*, không thuộc về một bảng lương.

#### N10. Số dư đầu kỳ của lương

Doanh nghiệp bắt đầu dùng mmerp giữa năm nhập số liệu từ hệ thống cũ, đủ chi tiết cho báo cáo tháng, quý và quyết toán năm:

- thu nhập chịu thuế lũy kế, thuế đã khấu trừ, các khoản đóng, các khoản giảm trừ;
- ngày trả và số tiền của từng lần trả trước đó;
- nghĩa vụ lương còn phải trả.

Số dư đầu kỳ **không phải bảng lương**: không đi qua engine, không khóa kỳ, không sinh dòng nghiệp vụ, để không trùng chi phí, nghĩa vụ và bút toán mà số dư đầu kỳ của sổ cái đã ghi.

#### Lưu ý cho N3

Thuế của người nghỉ việc sẽ tăng. Chỉ áp dụng cho bảng lương tính sau khi nâng cấp. Các ca mẫu có người nghỉ (C03, C18, C19) phải được kế toán xem lại.

## I. Quyết định kiến trúc

Repo không giữ ADR riêng ([agents/domain.md](./agents/domain.md)); khi được duyệt, mỗi quyết định chuyển vào tài liệu mô tả hành vi tương ứng.

### ADR-1: Gói quốc gia là package Go trong binary

**Đã được đồng ý.** **Phương án khác:** plugin nạp lúc chạy; dịch vụ riêng; script trong DB. **Vì sao:** không cần Internet, kiểm bằng trình biên dịch, test trong CI, không chạy code lạ. **Giới hạn:** phương pháp mới và mẫu biểu mới cần nâng cấp mmerp.

### ADR-2: Kết quả là danh sách item có `class`

**Phương án khác:** giữ trường cố định; thêm cột theo nước. **Hệ quả:** mất kiểm kiểu theo từng quỹ ở frontend; bù bằng `localisationtest` (mọi item có bản dịch `vi`, `en` và posting kind) và kiểm bất biến.

### ADR-3: Không có ngôn ngữ công thức

**Phương án khác:** CEL, Starlark, công thức kiểu Excel. **Vì sao:** phương pháp và bảng điều kiện phủ mọi thao tác đã nêu; công thức kéo theo editor, debug, thứ tự phụ thuộc, và làm yếu bất biến "kiểm được bằng máy". **Xem lại khi:** ba yêu cầu thật không diễn đạt được *và* không đáng thành phương pháp chung. Khi đó công thức vào như **một phương pháp nữa** (`formula`), dùng thư viện biểu thức có sẵn, không vòng lặp, chỉ thấy các trường đã khai báo. [G.4](#g4-khoản-lương-khó) cho thấy mô hình dữ liệu không phải đổi.

### ADR-4: Policy bundle bất biến, lớp thay đổi riêng

**Đã duyệt (D2).** **Phương án khác:** ở [D.4](#d4-vòng-đời-bundle). **Vì sao:** cập nhật luật không cần deploy, giữ được nguồn gốc, quay lại được. **Hệ quả:** có bước duyệt, nên có nguy cơ quên; hệ thống nhắc rồi chặn. **Giới hạn:** bản gộp chỉ là đề xuất, nên khách tùy chỉnh nhiều thì mỗi lần nâng cấp phải quyết định nhiều.

### ADR-5: Khoản, quỹ, thuế là dữ liệu có kiểu, phương pháp là code

**Đã duyệt (D1).** **Phương án khác:** scheme trong Go; engine metadata toàn phần. **Vì sao:** xem [ranh giới](#ranh-giới-giữa-cấu-hình-và-code). **Hệ quả:** engine có trình diễn giải; nghĩa của phương pháp đóng băng khi phát hành. **Giới hạn:** từ vựng mới cần code.

### ADR-6: Một bảng lương thuộc một pháp nhân, một nước, một tiền tệ

**Phương án khác:** bảng lương nhiều nước. **Vì sao:** khớp nghĩa vụ pháp lý, khóa kỳ, hạch toán hiện có. **Giới hạn:** tập đoàn chạy nhiều bảng lương; báo cáo gộp là việc khác.

### ADR-7: `pay_date` là mốc riêng, bắt buộc

**Phương án khác:** suy từ setting "trả ngày N tháng sau". **Vì sao:** ngày này quyết định thuế, nên phải nằm trên chứng từ được duyệt. **Khi xây:** form điền sẵn theo bảng lương gần nhất của pháp nhân (cùng ngày, cùng độ trễ) thay cho setting: không phải cấu hình gì, và người làm lương thường không có quyền sửa thiết lập pháp nhân. Về lâu dài lịch trả lương (N11) là nguồn của ngày trả dự kiến, suy từ kỳ trước chỉ là phương án dự phòng.

### ADR-8: `Coverage` là lý do, không phải `bool`

Xem [D.5](#d5-bundle-việt-nam).

### ADR-9: `Person` tối thiểu

**Phương án khác:** giữ chuỗi `previous_id`; chuyển mọi trường cá nhân sang person. **Vì sao:** chuỗi buộc hồ sơ trước phải nghỉ nên không diễn đạt được việc làm song song, và năm truy vấn đã phải đệ quy qua nó. Chuyển trường cá nhân là thay đổi lớn về quyền xem, chưa cần.

### ADR-10: Bảng lương chốt giữ chính sách của chính nó

**Đã duyệt (D5).** **Phương án khác:** bitemporal toàn phần; chặn mọi thay đổi chạm kỳ đã chốt như hiện nay. **Vì sao:** tách lịch sử khỏi cấu hình, nên nhập được luật hồi tố. **Hệ quả:** bỏ việc chặn cho quy định pháp định, giữ cho chứng từ nguồn.

### ADR-11: Chênh lệch hồi tố là hiệu của hai trạng thái

**Phương án khác:** cộng dồn chênh lệch của từng lần đổi luật. **Vì sao:** so *đáng hưởng* với *đã ghi nhận* thì chạy lại, hủy, rút lại, đổi nhiều lần đều tự đúng. **Hệ quả:** mọi điều chỉnh cần `item` và kỳ gốc. **Giới hạn:** điều chỉnh tay không có `item` phải đối chiếu bằng mắt.

### ADR-12: `kind` chung cộng `item` trong hạch toán

**Phương án khác:** mỗi quỹ một `kind`; dimensions tổng quát ngay. **Vì sao:** `kind` là tập đóng khai trong Go, còn quỹ là dữ liệu. **Giới hạn:** khoản dưới ba người nhận mất danh tính ở sổ cái.

## J. Quyết định và câu hỏi mở

### Đã quyết (2026-12-24)

| # | Quyết định |
| --- | --- |
| Kiến trúc | Engine thuần; lõi không biết quốc gia; chính sách có kiểu; bundle bất biến; lớp ghi đè riêng; gói Go tùy chọn; ảnh chụp; chưa có công thức; Xland là acceptance test |
| Q1 | Thay đổi pháp định: người duyệt khác người soạn, không tắt được. Chính sách công ty: công ty tự chọn quy trình |
| Q2 | Chặn gửi duyệt khi cập nhật chưa xử lý đã đến ngày áp dụng và thật sự ảnh hưởng kỳ đó. Mô phỏng luôn được. Hoãn cần quyền, lý do, thời hạn |
| Q3 | Đối tác trước mắt: tính lương, thuế, đóng góp trong khả năng engine. Chưa gồm báo cáo pháp định và nộp điện tử |
| Đợt 1 | Ba PR, phát hành cùng nhau, không đổi kết quả tính lương |

### Giới hạn còn lại

- Đối tác **tính lương** được một nước mới, chưa **kê khai** được. Và phải chờ đợt 4: trước đó chỉ có Việt Nam, kỳ tháng, tiền tệ không số lẻ.
- Một kỳ chỉ tính được một phiên bản chính sách và một nơi làm việc; tình huống khác bị chặn, không đoán.
- Phép nhân hai số lượng và `max` giữa hai khoản cần phương pháp mới hoặc nhập tay.
- Hệ thống không biết luật nói gì: nó bắt có căn cứ và hai người, không chặn được việc cùng khai sai.
- Chạy lại chính xác lịch sử chỉ được hứa khi `engine_version` không đổi.

### Quyết định khó đảo ngược

| Quyết định | Khóa lại từ khi nào |
| --- | --- |
| Hình dạng `items` và ảnh chụp trong bảng lương đã chốt | PR 2: phải đọc được mãi mãi |
| `ID` của object không đổi, không dùng lại | PR 2: ảnh chụp trỏ vào nó |
| Nghĩa của phương pháp đóng băng | Bản phát hành đầu tiên có PR 2 |
| `pay_date` quyết định kỳ thuế | N1: ảnh hưởng tờ khai đã nộp |
| `item` trong sổ cái | N6: khách dựng quy tắc tài khoản trên nó |
| Định dạng file bundle | C3: từ khi đối tác phân phối, chỉ thêm chứ không đổi |

PR 1 không khóa gì.

### Câu hỏi mở

Cần kế toán hoặc chuyên gia xác nhận **trước khi xây N2, N3 và N8**. Đợt 1 và N1 không đụng tới câu nào. "Mặc định tạm" chỉ để thiết kế: **không giả định chưa xác nhận nào trở thành quy tắc mặc định khi chạy thật.**

| # | Câu hỏi | Mặc định tạm |
| --- | --- | --- |
| K1 | Khấu trừ 10% xét theo ngày trả sau ngày nghỉ, hay mọi khoản trả cho người đã nghỉ? | **Đã rõ:** trả *sau* khi hợp đồng chấm dứt, Điều 50.2 Nghị định 253/2026/NĐ-CP; Thuế Đà Nẵng trả lời cùng cách hiểu. Trả đúng ngày chấm dứt thì chưa rõ |
| K2 | Người đã nghỉ có được làm cam kết để tạm chưa khấu trừ? | **Đã rõ một phần:** chỉ người *chỉ có* thu nhập diện 10% trong năm. Người đã có thu nhập lũy tiến, kể cả ở nơi khác, thì không |
| K3 | Hợp đồng thứ hai có tính vào kinh phí công đoàn 2%? | Không |
| K4 | Khoản hỗ trợ trả đều hằng tháng có phải đóng BHXH? Điều 31.1.b tính cả khoản bổ sung thường xuyên, ổn định [3] | HR chọn; cảnh báo khi không đánh dấu |
| K5 | Chênh lệch bảo hiểm hồi tố: chỉ liệt kê để làm hồ sơ truy đóng, hay trừ luôn vào kỳ mở? | Chỉ liệt kê |
| K6 | Năm chỉ có 11 lần trả lương: quyết toán được giảm trừ bản thân mấy tháng, theo căn cứ nào? | **Đã rõ:** đủ 12 tháng, Điều 48.1.b Nghị định 253/2026/NĐ-CP. Đã xây |

## Nguồn

Số liệu các nước dùng để thử thiết kế, không phải tư vấn tuân thủ. **Với Việt Nam, tôi mới đọc nguyên văn Điều 31.1 Luật 41/2024; các điểm khác lấy từ nguồn thứ cấp** vì trang văn bản gốc không truy cập được. Quy tắc 14 ngày và Điều 168.3 cũng cần đối chiếu nguyên văn trước khi viết code.

1. Nghị định 253/2026/NĐ-CP, tóm tắt: [tax24](https://tax24.com.vn/thuedientu/tin-tuc/tin-tuc-chung/nghi-dinh-so-2532026-nd-cp-quy-dinh-ve-thue-thu-nhap-ca-nhan-6782.html), [MISA](https://helpamis.misa.vn/amis-tien-luong/kb/tinh-thue-tncn-10-cho-nhan-vien-nghi-viec-truoc-thoi-diem-chi-tra-luong-theo-nghi-dinh-253-2026-nd-cp/)
2. Hướng dẫn của Thuế Hà Nội, 11/2026: [Thời báo Tài chính Việt Nam](https://thoibaotaichinhvietnam.vn/doanh-nghiep-van-phai-khau-tru-thue-thu-nhap-ca-nhan-voi-cac-khoan-chi-tra-sau-cham-dut-hop-dong-lao-dong-206758.html)
3. Luật 41/2024/QH15, Điều 31.1: [hethongphapluat](https://hethongphapluat.com/luat-bao-hiem-xa-hoi-2024/khoan-1-dieu-31)
4. BHXH Việt Nam trả lời về làm việc hai nơi, 11/2026: [CafeF](https://cafef.vn/lam-viec-dong-thoi-tai-hai-noi-tinh-dong-bhxh-the-nao-188261109134757712.chn), [Luật sư Việt Nam](https://lsvn.vn/lam-viec-dong-thoi-tai-hai-noi-tinh-dong-bhxh-the-nao-a182532.html)
5. Thử việc và BHXH: [Thư viện Pháp luật](https://thuvienphapluat.vn/lao-dong-tien-luong/nam-2026-thu-viec-co-dong-bhxh-khong-61515.html)
6. CPF Board: [tỷ lệ đóng](https://www.cpf.gov.sg/employer/employer-obligations/how-much-cpf-contributions-to-pay), [thay đổi năm 2026](https://www.cpf.gov.sg/member/infohub/news/news-releases/cpf-related-changes-taking-place-in-2026-what-you-need-to-know)
7. CPF Board: [phân loại OW và AW](https://www.cpf.gov.sg/employer/employer-obligations/what-constitutes-wages-for-cpf-contributions)
8. IRS: [Publication 15 (2026)](https://www.irs.gov/pub/irs-prior/p15--2026.pdf); SSA: [Contribution and Benefit Base](https://www.ssa.gov/oact/cola/cbb.html)
9. Pennsylvania Department of Revenue: [Employer Withholding](https://www.pa.gov/agencies/revenue/resources/tax-types-and-information/employer-withholding)
10. 日本年金機構: [厚生年金保険の保険料](https://www.nenkin.go.jp/service/kounen/hokenryo/hoshu/20150515-01.html); trần thưởng qua [Money Forward](https://biz.moneyforward.com/support/payroll/faq/incentive/inc05.html)
11. 日本年金機構: [標準報酬月額の決定](https://www.nenkin.go.jp/section/faq/kounen/hyoujunhoushu/20140602-02.html)
12. 茨城県: [個人住民税 特別徴収の手引き](https://www.pref.ibaraki.jp/somu/shichoson/zeisei/kyuyotokucho/documents/tokubetuchosyutebikir8.pdf)
