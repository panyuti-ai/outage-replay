# outage-replay

[English](README.md)

把真的發生過的 K8s 大事故，搬到你自己的電腦上重演一次，換你值班。

    ./oncall start

它會開幾台小機器、開一間商店，然後有人上了一個改動，商店就照著那家公司當年的樣子倒掉，連 `kubectl` 都可能沒反應。你先把商店救回來，再改掉一個東西讓它不會發生第二次。最後工具會把一模一樣的改動再上一次，看你改得對不對。

| 事故 | 發生什麼事 | 怎麼開始 |
| --- | --- | --- |
| [OpenAI，2024 年 12 月 11 日](https://status.openai.com/incidents/ctrsv3lwd797) | 一個監控工具把 API server（K8s 的總機）打爆，DNS 跟著倒 | `./oncall start` |
| [Reddit，2023 年 3 月 14 日](https://www.reddit.com/r/RedditEng/comments/11xx5o0/you_broke_reddit_the_piday_outage/) | 升級一切順利，然後每一頁都打不開 | `./oncall start reddit-2023` |
| [Grafana Labs，2019 年 7 月 19 日](https://grafana.com/blog/how-a-production-outage-was-caused-using-kubernetes-pod-priorities/) | 來了一個大客戶，其他客人全部不能下單 | `./oncall start grafana-2019` |

## 試試看

需要 Linux 或 WSL、4 顆 CPU、4 GB 可用記憶體、大約 4 GB 硬碟，還有 Docker、[kind](https://kind.sigs.k8s.io)、kubectl。

    git clone https://github.com/panyuti-ai/outage-replay && cd outage-replay
    export ONCALL_LANG=zh   # 說明用中文
    ./oncall start     # 後面可以加別場的名字。幾分鐘後呼叫器會響
    ./oncall status    # 客人現在看到什麼
    ./oncall shell     # 開始動手，你打的指令會進報告
    ./oncall hint      # 給一個提示，會算次數
    ./oncall done      # 檢查商店是不是真的好了
    ./oncall prove     # 把同一個改動再上一次
    ./oncall stop      # 全部刪掉

如果開始的第 2 步失敗，多半是系統的檔案監看名額太少。`sudo sysctl fs.inotify.max_user_instances=512` 可以放寬[這個上限](https://kind.sigs.k8s.io/docs/user/known-issues/)，重開機後會變回來。

每值一次班，`reports/` 裡會多一份報告：客人斷線多久、你幾分幾秒打了什麼、你的修法有沒有擋住。

## 真的擋得住嗎

<details><summary>有雷：OpenAI 那場的測試結果</summary>

![同一個改動上三次，每一秒客人打不打得開商店](docs/replay.zh.svg)

一模一樣的改動再上一次，看兩分鐘，用 4 顆 CPU 的機器：

| 先改了什麼 | 120 次裡打不開幾次 | `kubectl` 沒回應 |
| --- | --- | --- |
| 什麼都不改 | 95、98、76、101、62 | 大部分時間 |
| 把 DNS 搬離總機那台 | 0、0、0、0 | 大部分時間 |
| 給監控工具一點點額度 | 0、0 | 從來沒有 |

另一台用 WSL 的電腦，搬走 DNS 後結果也一樣：120 次裡 0 次打不開，`kubectl` 14 次裡有 11 次沒回應。

中間那一列最有意思：總機一樣倒，卻沒有客人發現。為什麼它反而可能是比較好的選擇，寫在[解答](cases/openai-2024/answer/README.zh.md)裡。

</details>

<details><summary>有雷：Reddit 那場的測試結果</summary>

一模一樣的改動再上一次，看兩分鐘：

| 先改了什麼 | 120 次裡打不開幾次 | `kubectl` 沒回應 |
| --- | --- | --- |
| 什麼都不改 | 119 | 從來沒有 |
| 每台機器都直接跟每台講 | 119 | 從來沒有 |
| 網路改用新的官方標籤挑機器 | 0 | 從來沒有 |
| 網路改用你自己的標籤挑機器 | 0 | 從來沒有 |

另一台用 WSL 的電腦，改用自己的標籤後結果一樣：120 次裡 0 次打不開，`kubectl` 每次都有回應。

`kubectl` 從頭到尾都有回應，而且看不出哪裡有問題，這場就難在這裡。第二列為什麼沒用、最後兩列哪一種在下次改名時也擋得住，寫在[解答](cases/reddit-2023/answer/README.zh.md)裡。

</details>

<details><summary>有雷：Grafana 那場的測試結果</summary>

一模一樣的改動再上一次，看兩分鐘：

| 先改了什麼 | 120 次裡打不開幾次 | `kubectl` 沒回應 |
| --- | --- | --- |
| 什麼都不改 | 119 | 從來沒有 |
| PodDisruptionBudget：規定至少留 2 個 store | 117 | 從來沒有 |
| 我們的 store 改用 `high` | 0 | 從來沒有 |
| `medium` 不再是預設值 | 0 | 從來沒有 |
| `medium` 不准擠掉別人 | 0 | 從來沒有 |

第二列是陷阱：看起來就是為這種事做的，卻擋不住。原因和最後三列各自的代價，寫在[解答](cases/grafana-2019/answer/README.zh.md)裡。

另一台用 WSL 的電腦，把 store 改成 `high` 後結果一樣：120 次裡 0 次打不開，`kubectl` 每次都有回應。

</details>

## 跟真的差在哪

OpenAI：

- 真的那次是機器非常多、總機大小正常。這裡是工作量正常、總機很小：1 顆 CPU、1.8 GB。壞掉的順序一樣，規模不一樣。
- 這裡只有一個叢集、一台總機。OpenAI 有幾百個叢集，那次大型的大多中了。
- 這裡的客人每次都重新查地址，所以沒有真實事故裡「舊地址還能撐 20 分鐘」那一段。
- 這裡收回改動只要一行指令。真的那次，工程師被鎖在門外，三條路同時試才進得去。

Reddit：

- 只重演升級裡真正出事的那一步，用的是現在的 K8s 版本，其他步驟都省略。
- Reddit 有好幾份的東西，這裡都只有一份。安檢程式什麼都放行，Reddit 用的是 Open Policy Agent。
- Reddit 當時沒有及時找到原因，從備份還原整個叢集，總共 314 分鐘。這裡你找得到。

Grafana：

- 這裡我們有 3 個 store，新客戶有 2 個。Grafana 比這多。這裡幾秒就擠完了。
- 這裡的 store 離開前要花 20 秒把訂單寫下來。真的那種，手上最多有 12 小時的資料。
- 備用機器早就做好，只是關著。Grafana 是把叢集加大。
- `prove` 會先回到事故前一晚：store 在有優先順序之前就在跑，備用機器也都關著。

## 也可以看看

- [sevzero](https://github.com/runbook-cloud/sevzero) 題目多很多（2026 年 12 月 27 日有 176 題），也有一題是照 OpenAI 那次事故做的。照它自己的說明，那一題練的是單台機器上「請求被限速」，題目也會告訴你要修什麼。想練得廣就選它。
- [Kubelings](https://labs.iximiuz.com/courses/kubelings-dbd840c8/module-09/incident-reddit-piday) 把 Reddit 那次講得很清楚，還有幾題問答，但沒有真的叢集可以修。
- [SREGym](https://arxiv.org/abs/2605.07161) 把公開的事故報告做成給 AI 考的題目，其中一題也是照 Grafana 這份報告做的。

[這是做給誰的](docs/PRODUCT.md) · [怎麼做的](docs/DESIGN.md) · [會對你的電腦做什麼](docs/SECURITY.md)
