# Bug Reproduction

## Bug
延迟的逾期状态更新可覆盖已经完成的归还；归还条件更新冲突还会留下预写记录。

## Trigger
固定归还先提交、逾期后写入的顺序，并单独让归还条件更新返回冲突。

## Error
`WARNING: DATA RACE`，出现 `stale overdue transition unexpectedly succeeded`、概览仍为逾期以及 `failed return left ghost record`。
