# Bug Reproduction

## Bug
归还后处于空闲状态的资产可被删除，即使领用和归还历史仍引用该资产。

## Trigger
完成资产领用与归还，再删除该资产并读取资产详情、归还记录和概览。

## Error
`asset with history was deleted`，资产详情返回不存在，概览资产数量和总额变为零。
