# Bug Reproduction

## Bug
归还流程在领用单更新失败时保留已创建的归还记录，并可能提前改变领用状态。

## Trigger
完成资产领用后提交归还，让存储层的领用单更新返回冲突，再读取三个实体。

## Error
归还调用返回冲突，同时出现 `failed return left a return record: total=1`。
