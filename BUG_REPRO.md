# Bug Reproduction

## Bug
同一领用单的两个并发归还请求都能成功，并各自生成归还记录。

## Trigger
用同步栅栏让两个归还请求同时读到未归还状态，再一起提交。

## Error
`WARNING: DATA RACE`，并报告 `return committed more than once: successes=2 total=2`。
