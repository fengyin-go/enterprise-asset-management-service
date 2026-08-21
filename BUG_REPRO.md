# Bug Reproduction

## Bug
装有 nil 存储指针的非 nil 接口通过服务装配，所有后续请求都在存储调用处 panic。

## Trigger
把 nil `*MemoryStore` 作为 `Store` 传给服务，依次创建分类并查询分类列表。

## Error
两个请求都返回 `500` 和 `服务器内部错误`，日志记录 `invalid memory address or nil pointer dereference`。
