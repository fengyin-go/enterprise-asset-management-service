# Bug Reproduction

## Bug
仍被子分类和资产引用的父分类可以被删除，留下悬空引用和空白统计名称。

## Trigger
建立父子分类并给父分类挂载资产，然后删除父分类并读取详情与概览。

## Error
`referenced parent category deletion unexpectedly succeeded`，概览中的分类名称为空。
