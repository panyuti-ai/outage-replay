## 提示 1
客人其實連得到商店，是商店說「不行」。一張訂單要 2 個 store 存好，我們應該有 3 個。現在剩幾個？
`kubectl get pods -A -o wide | grep store` 會列出我們的和新客戶的。

## 提示 2
`Pending` 的意思是：沒有機器放得下它。一個 store 要一台機器 60% 的記憶體，所以一台只放得下一個。
我們的 store 早上還在跑。打 `kubectl -n shop get events --sort-by=.lastTimestamp | grep -i preempt`，看它們的位子是怎麼不見的。

## 提示 3
K8s 可以停掉正在跑的 pod，把位子讓給更重要的 pod。誰重要，只比一個數字（priority，優先順序）：
`kubectl get pods -A -o custom-columns=NAME:.metadata.name,NAMESPACE:.metadata.namespace,PRIORITY:.spec.priority | grep store`
沒有人在 store 的設定裡寫過數字。打 `kubectl get priorityclass`，看數字從哪來、什麼時候開始有的。pod 只有在出生那一刻會拿到數字，之後不會變。

## 提示 4
5 個 store 要位子，只有 3 台機器開著。要嘛請新客戶先等（`kubectl -n big-customer scale deploy store --replicas=0`），要嘛多開機器（`docker start oncall-worker4 oncall-worker5`）。
Grafana 當時是多開機器。兩種都有用，但只有一種留得住新客戶。

## 提示 5
3 個 store 都回來了，客人還是不能下單？那就看站在它們前面的程式 gate：`kubectl -n shop get pods`，再打 `kubectl -n shop describe pod -l app=gate`。
合作店家把沒送成功的訂單全部留著，現在一口氣送過來（`kubectl -n shop logs deploy/partners --tail=3`）。gate 處理的時候，會把每一包訂單先放在記憶體裡。它最多可以用多少記憶體？

## 提示 6
後半場先想一個問題：只剩一個位子的時候，該給誰？我們的 store，還是沒寫數字的新東西？
可以改的地方不只一個，改一個就好，然後跑 `./oncall prove`。它會先回到事故前一晚，把備用機器關掉，再幫大客戶開一次 store。
