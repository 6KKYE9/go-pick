# go-pick

这种边角活儿天天干，写一次工具省下往后所有时间。

## 用法

```
go-pick -ext .go .                     # 列出所有 .go 文件
go-pick -name test .                   # 文件名含 test 的文件
go-pick -ext .log -copy ./backup .     # 复制匹配文件到 backup
go-pick -ext .tmp -move ./trash .      # 移动匹配文件到 trash
```
