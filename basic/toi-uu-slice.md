# Tổng kết về Slice trong Go (Cơ chế, Hiệu năng & Bộ nhớ)

## 1. Slice Literal là gì?
* **Ý nghĩa:** *Literal* (nghĩa đen / trực tiếp) chỉ việc khai báo tường minh giá trị thực tế của slice ngay trong mã nguồn, thay vì khởi tạo qua hàm `make`.
* **Ví dụ:**
  ```go
  s := []bool{true, true, false} // Slice literal (không ghi độ dài trong [])
  a := [3]bool{true, true, false} // Array literal (có ghi rõ độ dài)
  ```
* **Bản chất:** Go tạo ngầm một mảng nền (*underlying array*) `[3]bool` rồi trả về một slice header trỏ tới mảng đó.

---

## 2. Quy tắc tăng trưởng Capacity (`nextslicecap` từ Go 1.18+)
Khi `append` vượt quá `cap` hiện tại, Go cấp phát mảng mới và copy dữ liệu sang theo công thức chuyển tiếp mượt mà tại mốc **256 phần tử**:

* **Khi `oldCap < 256`:** Nhân đôi sức chứa (`newcap = oldCap * 2`).
* **Khi `oldCap >= 256`:** Tăng trưởng giảm dần từ `2.0x` về tiệm cận `1.25x`:
  $$\text{newcap} += \frac{\text{newcap} + 3 \times 256}{4} \quad (\approx 1.25 \times \text{oldCap} + 192)$$
* **Hai bước chốt cuối trước khi cấp phát RAM:**
  1. Nếu `newLen` yêu cầu lớn hơn `newcap` vừa tính $\rightarrow$ lấy `newcap = newLen`.
  2. **Memory Size Class Alignment:** Nhân `newcap` với số byte của kiểu dữ liệu, sau đó làm tròn lên theo các ô chuẩn bộ nhớ của Go (`8, 16, 32, 48, 64...` bytes). *(Đây là lý do `len=5` với `[]int` 64-bit chiếm 40 bytes được làm tròn lên ô 48 bytes $\rightarrow$ `cap = 6`)*.

---

## 3. Tối ưu hiệu năng bằng Pre-allocate (`make`)
Khi biết trước số lượng phần tử tối đa, luôn cấp phát trước bộ nhớ để tránh chi phí cấp phát lại (`mallocgc`) và giảm tải cho Garbage Collector (GC).

| Cách khởi tạo | Cách dùng phù hợp | Đặc điểm hiệu năng (đo trên Apple M2 Pro, `size = 10,000`) |
| :--- | :--- | :--- |
| `var s []T` + `append` | Không thể ước lượng trước kích thước | Tốn ~30,753 ns/op, **19 allocs/op**, dư thừa nhiều rác bộ nhớ trung gian. |
| `make([]T, 0, cap)` + `append` | Lọc dữ liệu (số phần tử kết quả $\le$ `cap`) | Nhanh gấp ~3.7x (~8,274 ns/op), chỉ **1 allocs/op**, không bị dư giá trị zero. |
| `make([]T, len)` + `s[i] = val` | Ánh xạ 1-1 (biết chính xác độ dài) | Nhanh nhất (~7,866 ns/op), **1 allocs/op**, bỏ qua bước kiểm tra bounds của `append`. |

---

## 4. Rò rỉ bộ nhớ (Memory Leak) & Cách phòng tránh

### Nguyên nhân
* **Cắt sub-slice (`raw[:10]`):** Chỉ tạo ra slice header mới trỏ chung vào mảng nền khổng lồ ban đầu. GC không thể thu hồi mảng gốc chừng nào sub-slice nhỏ còn được tham chiếu.
* **Thu nhỏ slice chứa con trỏ (`[]*T`):** Cắt bớt phần đuôi (`s = s[:len(s)-1]`) không tự xóa tham chiếu con trỏ nằm ở phần tử bị cắt trong mảng nền.

### Cách khắc phục
1. **Tách khỏi mảng nền lớn bằng `copy` hoặc `slices.Clone` (Go 1.21+):**
   ```go
   // Cách 1: Dùng copy
   header := make([]byte, 10)
   copy(header, raw[:10])

   // Cách 2: Dùng thư viện chuẩn slices
   header := slices.Clone(raw[:10])
   ```
2. **Xóa tham chiếu con trỏ trước khi thu nhỏ slice:**
   ```go
   s[len(s)-1] = nil // Giải phóng tham chiếu cho GC
   s = s[:len(s)-1]
   // Hoặc dùng slices.Delete(s, i, j) / clear(s[newLen:]) từ Go 1.21+
   ```