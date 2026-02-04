5. EPIC 5 – Messaging & Channel
Mục tiêu Epic
Epic này cho phép người dùng:
- Tạo và tham gia các Channel chat theo mô hình broadcast
- Đảm bảo thông tin tập trung, không loãng
- Cung cấp cơ chế kiểm soát, báo cáo và xử lý vi phạm
- Hỗ trợ chia sẻ, điều hướng và quản lý thành viên một cách an toàn
Channel trong Yaah Connect là kênh thông báo / điều phối, không phải chat hai chiều.

---
Actor Types
This content is only supported in a Lark Docs

---
Permission Matrix
This content is only supported in a Lark Docs

---
5.3 User Stories

---
US-5.1 – Create Channel
As a user
I want tạo Channel chat
So that tôi có thể host và điều phối hoạt động / cộng đồng.
Acceptance Criteria
- Bất kỳ user nào cũng có thể tạo Channel
- Khi tạo Channel, user phải:
  - Đặt tên Channel (bắt buộc)
  - Ảnh đại diện
  - Chọn loại Channel (bắt buộc):
    - Công khai (Public)
    - Riêng tư (Private)
  - Mô tả ngắn
  - Tin nhắn Welcome (chỉ có khi Channel Private)
- User tạo Channel mặc định là Host
Business Rules
- Channel Private vẫn hiển thị trong tìm kiếm công khai, không bị ẩn
- Tên Channel KHÔNG unique, cho phép trùng nhau 
Edge Cases / Exceptions
- User bị block hoặc suspended KHÔNG cho phép tạo Channel

---
US-5.2 – Join Channel
As a user
I want tham gia Channel
So that tôi có thể theo dõi thông tin và hoạt động trong Channel đó.
Acceptance Criteria
- User có thể:
  - Tìm kiếm và join Channel Public
  - Gửi request join Channel Private
- Với Channel Publish:
  - User có thể đọc tin nhắn Welcome + Mô tả và Tin nhắn của host đã nhắn
  - User có thể Join Channel ngay mà không cần Host approve
- Với Channel Private:
  - Host phải approve thì user mới trở thành member
  - User chỉ có thể đọc tin nhắn Welcome + Mô tả để biết về thông tin của Channel để ra quyết định có Join hay không?
Business Rules
- User chưa được approve không nhận thông báo
- Join thành công → bắt đầu nhận push + in-app notification
- User bị kick trước đó có thể Join lại bình thường. Chưa có logic Block & Unblock

---
US-5.3 – Leave Channel
As a member
I want rời khỏi Channel
So that tôi không còn nhận thông báo từ Channel đó.
Acceptance Criteria
- Member có thể chủ động Leave Channel
- Sau khi leave:
  - Không nhận push notification
  - Không nhận in-app notification
Business Rules
- Leave ≠ Kick
- Leave không xoá lịch sử Channel
Edge Cases
- Host leave Channel:
  - Giải tán Channel --> Đổi trạng thái của Channel thành "Archived" --> Không hiển thị trên UI của client, không tìm thấy 
  - Hoặc Transfer host (out of scope)

---
US-5.4 – Kick Member
As a host
I want kick member khỏi Channel
So that tôi có thể kiểm soát chất lượng và hành vi trong Channel.
Acceptance Criteria
- Host có thể kick bất kỳ member nào
- Member bị kick:
  - Bị remove khỏi Channel
  - Không nhận thông báo nữa
Business Rules
- Member bị kick CÓ thể join lại
- Host không thể kick chính mình
Edge Cases
- Kick không xoá lịch sử tin nhắn đã nhận
- Kick không xoá reaction tin nhắn của member bị kick

---
US-5.5 – Send Message (Host only)
As a host
I want gửi tin nhắn trong Channel
So that tôi có thể thông báo và điều phối hoạt động.
Acceptance Criteria
- Chỉ Host có thể gửi tin nhắn
- Tin nhắn được gửi đến:
  - In-app notification
  - Push notification cho member
Business Rules
- Tin nhắn là broadcast, không reply thread
- Không hỗ trợ gửi media giai đoạn này (nếu chưa có)
Edge Cases
- Gửi tin khi Channel empty → không lỗi, không push
- Host bị mất quyền → không gửi được

---
US-5.6 – Unsend Message (Host)
As a host
I want thu hồi tin nhắn đã gửi
So that tôi có thể sửa sai hoặc xoá thông tin không còn phù hợp.
Acceptance Criteria
- Host có thể unsend tin nhắn của chính mình
- Sau khi unsend:
  - Tin nhắn được thay thế bằng placeholder:
- “Tin nhắn đã bị thu hồi”
Business Rules
- Không khôi phục lại nội dung cũ
- Placeholder hiển thị cho tất cả member
Edge Cases
- Unsend tin nhắn đã bị report → vẫn unsend nhưng giữ log cho admin

---
US-5.7 – React Message (làm sau)
As a member
I want react vào tin nhắn của host
So that tôi có thể thả cảm xúc phản hồi nhanh mà không làm loãng Channel.
Acceptance Criteria
- Member có thể react (emoji)
- Member có thể un-react
- Host + Member thấy được tổng số reaction từng emoji của các thành viên khác
Business Rules
- Không cho comment / reply text
- Mỗi user chỉ có thể thả duy nhất 1 react bằng 1 emoji

---
US-5.8 – Report Message
As a member
I want report tin nhắn của host
So that tôi có thể báo cáo nội dung không phù hợp.
Acceptance Criteria
- Member có thể report tin nhắn
- Member có thể nhập lý do report
- Report gửi dữ liệu thành công về Database
- Member nhận được modal xác nhận đã gửi report thành công
Business Rules
- Report KHÔNG thông báo hoặc hiển thị cho Host
- Một message có thể bị report nhiều lần bởi những member khác nhau
- Một user chỉ có thể report duy nhất 1 lần mỗi msg
Edge Cases
- Tin nhắn đã unsend không thể report
[Image]

---
US-5.9 – Deeplink Channel
As a user
I want share deeplink Channel
So that người khác có thể truy cập nhanh Channel.
Acceptance Criteria
- Host hoặc Member đều có thể share deeplink
- Khi mở deeplink:
  - Nếu đã có app → mở Channel
  - Nếu chưa có app → redirect App Store / Play Store
Business Rules
- Deeplink không bypass permission
- Chỉ mở Channel không thực hiện auto Join

---
5.4 Notification Rules (Global)
- Member nhận:
  - Push notification
  - In-app notification
- Không nhận notification khi:
  - Đã leave
  - Bị kick
  - Channel đã giải tán (Archived)

---
5.5 Non-functional Requirements
- Gửi tin nhắn < 2s
- Push notification delivery best-effort
- Không mất tin nhắn khi refresh app

---
5.6 Explicit Out of Scope
- Chat hai chiều
- Phân quyền Owner/Admin/Member để nhắn tin
- Thread/Reply/Edit/Pin/Fwd/Share tin nhắn 
- Approve có điều kiện
- Mute theo thời gian
- Block/ Unblock
- Nhận report msg trên Portal
- Xử lý report
- Hạn chế lưu nội dung (không thể copy, save, fwd nội dung trong channel)
- Đặt mật khẩu Join Channel mà không cần Admin duyệt
- Auto delete msg sau khoản thời gian
- Xoá lịch sử chat
- Tim kiếm tin nhắn
- Gửi media
- Mute Channel theo khoản thời gian
- Các loại User (block/suspend/...)