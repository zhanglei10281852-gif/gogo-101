# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

对多项式求一次导之后，原来的多项式就不是原来那个了。用 certus roots -p 0,-2,0,1 -verify 跑 x^3-2x，三个根的区间都定得很准（宽度 7e-10，分别套住 -1.4142135623、0 和 1.4142135623），但 verified 三行全是 no，enclosure 跟输入的 bracket 一模一样、一步都没收窄，residual 更离谱：左边那个根的 residual 是 [-5.656854249670834, -5.656854238494944]，右边那个是 [73.53910513342657, 73.53910524518547]，而根附近的 p 值应该在 1e-15 量级。certus report 里 enclose largest root verified 从 yes 变成了 no，enclosure width 从 1.1e-15 变成 6.985e-10。不带 -verify 的 roots 完全正常，区间隔离本身没问题。库层面更直接：一个系数为 1,-3,0,2 的多项式在 x=2 处求值是 11，调一次 Derivative 之后再求值变成了别的数，打印系数发现最高次那一项被换成了导数的系数。我们的流程是先求导数拿去做区间牛顿，再用原多项式算残差，现在第二步用的已经不是同一个多项式了。请修复求导会改写被求导多项式的问题，同时保持导数系数本身正确、常数的导数为零、Trim 与 Clone 的独立性、Sturm 链与根隔离的结果不变，并保证全量测试通过。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-101
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-101.git
- parent SHA：3f0b6e7eff75714c9172c8a733939e3e2a2f627a

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-101.git bug-repro
cd bug-repro
git checkout --detach 3f0b6e7eff75714c9172c8a733939e3e2a2f627a
go test ./internal/sturm -run "^TestDerivativeLeavesThePolynomialAlone$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/sturm -run "^TestDerivativeLeavesThePolynomialAlone$" -count=1 -v
=== RUN   TestDerivativeLeavesThePolynomialAlone
    derivative_ownership_test.go:21: the polynomial changed to [1 -3 0 6], want [1 -3 0 2]
--- FAIL: TestDerivativeLeavesThePolynomialAlone (0.00s)
FAIL
FAIL	Certus/internal/sturm	0.002s
FAIL

```

stderr：

```text
warning: internal/sturm/derivative_ownership_test.go has type 100755, expected 100644
warning: internal/sturm/derivative_ownership_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/sturm -run "^TestDerivativeLeavesThePolynomialAlone$" -count=1 -v
=== RUN   TestDerivativeLeavesThePolynomialAlone
    derivative_ownership_test.go:21: the polynomial changed to [1 -3 0 6], want [1 -3 0 2]
--- FAIL: TestDerivativeLeavesThePolynomialAlone (0.01s)
FAIL
FAIL	Certus/internal/sturm	0.121s
FAIL

```

stderr：

```text
warning: internal/sturm/derivative_ownership_test.go has type 100755, expected 100644
warning: internal/sturm/derivative_ownership_test.go has type 100755, expected 100644

```

## 通过条件

对一个多项式调用 Derivative 之后，原多项式的系数与在任意点的取值都不变，返回的导数系数仍然是每项系数乘以它的次数；roots -p 0,-2,0,1 -verify 的两个外侧根重新报 verified yes、enclosure 宽度回到 1e-15 量级、residual 包含零；report 的 enclose 两行恢复为 yes 与 1.110e-15；常数多项式的导数为零多项式、Trim 与 Clone 仍返回独立副本、Chain 的元素次数与 CountRoots 的计数、Isolate 的三个区间与它们各自套住的根等既有行为不回归；定向测试、全量 go test ./... -count=1 与 go build ./... && go vet ./... 全部通过；校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成。
