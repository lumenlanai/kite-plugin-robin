# 云鸢知更插件

[English](README.md)

掌握项目走到哪一步：里程碑、要求及证据、计划条目与提议，以及等你处理的事。

## 连接账号

在云鸢 0.53.0 或更高版本安装「知更」插件，登录一次灵澜账号即可。云鸢只申请 `robin:mcp` 这一项权限。查看直接执行，部分操作每次都会先问你。

## 开发

这是纯远程插件：没有本地程序，也没有界面。打包需要 Make、jq 和 zip。

- `make check` 生成 `dist/robin-<版本>-any.zip`，运行测试并检查图标。
- 更新工具定义：把服务现在公布的定义替换进 `testdata/tools.json`，再运行 `make schemas`。增删工具还要改 `plugin.json` 和 `manifest_test.go` 里的对照表。

发布工作流可以手动演练：只列出产物及其 SHA-256，不会发布。

## 许可

[Apache-2.0](LICENSE)
