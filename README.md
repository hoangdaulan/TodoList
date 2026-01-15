# Project TodoList

## Tổng quan
Dự án **TodoList** được xây dựng với các đặc điểm sau:

## Công nghệ
- Chạy bằng **Docker**
- Sử dụng cơ sở dữ liệu **PostgreSQL**

## API
Hệ thống cung cấp các API:
- **CreateTodo** – Tạo mới một công việc
- **GetTodo** – Lấy danh sách hoặc chi tiết công việc
- **DeleteTodo** – Xóa công việc

## Cấu trúc dự án
Dự án được tổ chức theo các thành phần:
- **Repo** – Tầng truy cập dữ liệu
- **Handler** – Xử lý request/response
- **Middleware** – Xử lý trung gian (auth, logging, ...)
- **Route** – Định nghĩa các endpoint
- **Model** – Định nghĩa cấu trúc dữ liệu
