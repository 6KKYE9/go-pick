# go-pick

按扩展名或文件名筛选文件，支持复制/移动操作。默认递归扫描。

## 用法

```
go-pick -ext .go .                     # 列出所有 .go 文件
go-pick -name test .                   # 文件名含 test 的文件
go-pick -ext .log -copy ./backup .     # 复制匹配文件到 backup
go-pick -ext .tmp -move ./trash .      # 移动匹配文件到 trash
```
