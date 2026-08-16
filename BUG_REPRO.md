# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

按站点取可用测点的分组把质控判定为 fail 的测点也带了进来。构造三个测点：SITE-A 有一条 usable=true 的合格测点和一条 usable=false、verdict=fail 的测点，SITE-B 只有一条 usable=false 的测点。取可用分组时 SITE-A 返回了 2 条（那条 900000 的失败测点也在里面），SITE-B 甚至凭一条失败测点就出现在结果里，分组数变成 2；而“取全部测点”的分组返回 2 条和 1 条是对的。质控失败的测点本来不该影响任何下游统计，现在它们会进入按站点聚合的口径里。请修复可用测点分组，使它只保留质控允许用于趋势的测点、并且完全不出现只含失败测点的站点，同时保持分组内测点的原有顺序、“取全部测点”的分组行为、以及排序与其他分组辅助函数不变，并保证全量测试通过。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-80
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-80.git
- parent SHA：4022d211f2e46aa661083617de63173e3b192323

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-80.git bug-repro
cd bug-repro
git checkout --detach 4022d211f2e46aa661083617de63173e3b192323
go test ./internal/normalize -run "^TestUsableBySiteExcludesQualityFailures$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/normalize -run "^TestUsableBySiteExcludesQualityFailures$" -count=1 -v
=== RUN   TestUsableBySiteExcludesQualityFailures
    usable_grouping_regression_test.go:18: SITE-A usable points = 2, want only the quality-passing one
--- FAIL: TestUsableBySiteExcludesQualityFailures (0.00s)
FAIL
FAIL	FluWatershed/internal/normalize	0.002s
FAIL

```

stderr：

```text
warning: internal/normalize/usable_grouping_regression_test.go has type 100755, expected 100644
warning: internal/normalize/usable_grouping_regression_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/normalize -run "^TestUsableBySiteExcludesQualityFailures$" -count=1 -v
=== RUN   TestUsableBySiteExcludesQualityFailures
    usable_grouping_regression_test.go:18: SITE-A usable points = 2, want only the quality-passing one
--- FAIL: TestUsableBySiteExcludesQualityFailures (0.01s)
FAIL
FAIL	FluWatershed/internal/normalize	0.154s
FAIL

```

stderr：

```text
warning: internal/normalize/usable_grouping_regression_test.go has type 100755, expected 100644
warning: internal/normalize/usable_grouping_regression_test.go has type 100755, expected 100644

```

## 通过条件

对上述三个测点，可用分组中 SITE-A 只含那条合格测点（result_id 为 RES-1）、SITE-B 完全不出现、分组数为 1；取全部测点的分组仍为 SITE-A 两条、SITE-B 一条；日序列只用主目标基因、重复检测取均值并跳过失败结果、指标校正与流量/人口归一化、测点排序等既有行为不回归；定向测试、全量 go test ./... -count=1 与 go build ./... && go vet ./... 全部通过；校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成。
