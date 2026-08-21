# Bug Reproduction

## Bug
分类更新因重复编码被拒绝后，失败请求中的名称和编码仍污染详情与概览。

## Trigger
创建两个分类，再把第一个分类更新为第二个分类的编码，随后读取详情与统计。

## Error
更新返回冲突，同时报告 `rejected update changed category` 和 `rejected update polluted overview`。
