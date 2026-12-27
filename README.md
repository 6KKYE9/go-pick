# go-pick

一堆文件里按类型挑出来另存，翻文件夹 Ctrl+C、Ctrl+V 点到手软。

## 用法

```
go-pick -ext .go .                     # 列出所有 .go 文件
go-pick -name test .                   # 文件名含 test 的文件
go-pick -ext .log -copy ./backup .     # 复制匹配文件到 backup
go-pick -ext .tmp -move ./trash .      # 移动匹配文件到 trash
```
