# Bug Reproduction

## Bug
盘点明细切片在输入、存储和查询响应之间共享底层数组，后续请求会改写既有盘点单。

## Trigger
创建含一条明细的盘点单，复用输入切片，并发修改详情结果并再次查询列表。

## Error
`WARNING: DATA RACE`，并报告 `request items polluted stored stocktake`。
