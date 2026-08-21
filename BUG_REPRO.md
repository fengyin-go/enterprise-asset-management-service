# Bug Reproduction

## Bug
资产创建、详情和列表响应暴露存储中的同一可变对象，并发改写会污染后续详情与概览。

## Trigger
创建资产后并发改写创建响应并读取概览，再改写详情与列表响应后重新查询。

## Error
`WARNING: DATA RACE`，且出现 `create result polluted stored asset` 与 `list result polluted overview total`。
