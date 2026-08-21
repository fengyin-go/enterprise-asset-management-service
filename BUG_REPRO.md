# Bug Reproduction

## Bug
两个领用请求可同时通过空闲检查，为同一资产创建两张有效领用单。

## Trigger
用同步栅栏让两个请求同时读取一台空闲资产，然后一起继续提交。

## Error
`WARNING: DATA RACE`，并报告 `asset reserved more than once: successes=2 total=2`。
