# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

未缴订金的舱位到点不自动释放，帮我修掉。

现象：

1. 货代下单占了温控舱位但一直不缴订金。按规则二，开港前 72 小时进入窗口后，后台的订金释放扫描要把这类未缴订金的订舱释放掉、腾出舱位。
2. 实际跑扫描返回释放 0 条：不管当前时间是距开港 71 小时、24 小时，还是已经到了开港时刻，未缴订金的订舱都还挂在 pending，舱位一直被占着。
3. 因为舱位没腾出来，后面排在候补队列里的订舱也永远等不到晋升。
4. 已缴订金的订舱不该被动，这部分现在是对的。

复现：建一个开港时间在未来的航次，下一笔不缴订金的订舱，把时钟推到距开港 24 小时（或直接推到开港时刻），跑一次订金释放扫描，看释放条数和订舱状态。

期望行为：
- 距开港剩余时间小于等于 72 小时（含刚好 72 小时的临界点，以及已经到开港时刻）时，未缴订金的订舱必须被释放；
- 距开港还有 73 小时时不该释放；
- 已缴订金的订舱保住舱位；释放腾出的容量要晋升提交时间最早的候补订舱；
- 重复跑扫描不会再多释放（幂等），已关闭的航次整个跳过。

仓库里已有的测试能覆盖到这个行为。修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-a1047b-t012-01
- 仓库地址：https://github.com/11DingKing/go-a1047b-t012-01.git
- parent SHA：ae74bbd1c3f7c771068bf574c6f4933bd7b17a4e

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-a1047b-t012-01.git bug-repro
cd bug-repro
git checkout --detach ae74bbd1c3f7c771068bf574c6f4933bd7b17a4e
go test -timeout=120s ./internal/worker/ -run "^TestDepositRelease" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/worker/ -run "^TestDepositRelease" -count=1 -v
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/73h_before_the_gate
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/exactly_at_the_release_threshold
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-18T20:00:00Z, gate 2026-01-21T20:00:00Z)
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/71h_before_the_gate
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-18T21:00:00Z, gate 2026-01-21T20:00:00Z)
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/24h_before_the_gate
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-20T20:00:00Z, gate 2026-01-21T20:00:00Z)
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/at_the_gate_instant
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-21T20:00:00Z, gate 2026-01-21T20:00:00Z)
--- FAIL: TestDepositReleaseFiresInsideThePreGateWindow (0.00s)
    --- PASS: TestDepositReleaseFiresInsideThePreGateWindow/73h_before_the_gate (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/exactly_at_the_release_threshold (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/71h_before_the_gate (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/24h_before_the_gate (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/at_the_gate_instant (0.00s)
=== RUN   TestDepositReleaseKeepsPaidBookingsAndPromotesWaitlist
    deposit_window_test.go:92: released 0 bookings, want 2 (the two unpaid ones)
--- FAIL: TestDepositReleaseKeepsPaidBookingsAndPromotesWaitlist (0.00s)
=== RUN   TestDepositReleaseIsIdempotentAndSkipsClosedVoyages
    deposit_window_test.go:113: first sweep released 0, want 1
--- FAIL: TestDepositReleaseIsIdempotentAndSkipsClosedVoyages (0.00s)
FAIL
FAIL	arcticexpress/internal/worker	0.026s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/worker/ -run "^TestDepositRelease" -count=1 -v
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/73h_before_the_gate
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/exactly_at_the_release_threshold
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-18T20:00:00Z, gate 2026-01-21T20:00:00Z)
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/71h_before_the_gate
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-18T21:00:00Z, gate 2026-01-21T20:00:00Z)
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/24h_before_the_gate
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-20T20:00:00Z, gate 2026-01-21T20:00:00Z)
=== RUN   TestDepositReleaseFiresInsideThePreGateWindow/at_the_gate_instant
    deposit_window_test.go:51: released 0 bookings, want 1 (clock 2026-01-21T20:00:00Z, gate 2026-01-21T20:00:00Z)
--- FAIL: TestDepositReleaseFiresInsideThePreGateWindow (0.00s)
    --- PASS: TestDepositReleaseFiresInsideThePreGateWindow/73h_before_the_gate (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/exactly_at_the_release_threshold (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/71h_before_the_gate (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/24h_before_the_gate (0.00s)
    --- FAIL: TestDepositReleaseFiresInsideThePreGateWindow/at_the_gate_instant (0.00s)
=== RUN   TestDepositReleaseKeepsPaidBookingsAndPromotesWaitlist
    deposit_window_test.go:92: released 0 bookings, want 2 (the two unpaid ones)
--- FAIL: TestDepositReleaseKeepsPaidBookingsAndPromotesWaitlist (0.00s)
=== RUN   TestDepositReleaseIsIdempotentAndSkipsClosedVoyages
    deposit_window_test.go:113: first sweep released 0, want 1
--- FAIL: TestDepositReleaseIsIdempotentAndSkipsClosedVoyages (0.00s)
FAIL
FAIL	arcticexpress/internal/worker	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/worker/ -run "^TestDepositRelease" -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为：订金释放扫描的返回条数与订舱状态，覆盖「距开港 73h 不释放 / 恰好 72h 释放 / 71h 释放 / 24h 释放 / 已到开港时刻释放」五个时点，外加已缴订金保住舱位、候补晋升、重复扫描幂等、已关闭航次跳过
6. 不得通过修改或跳过测试、放宽断言使结果变绿
