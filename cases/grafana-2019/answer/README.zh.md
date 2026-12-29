# 發生了什麼事，還有一種解法

自己試過再看。Grafana 自己寫的報告：https://grafana.com/blog/how-a-production-outage-was-caused-using-kubernetes-pod-priorities/

## 發生了什麼事

Grafana 有一種程式叫 ingester，專門收客人送來的資料。它很大，機器上很少剛好有空位再放一個。所以星期四，團隊在叢集裡加了四種優先順序（priority class）。想法是好的：升級的時候，ingester 可以請小程式讓位。沒寫的東西一律算 `medium`。但已經在跑的 ingester 還是沒有優先順序，因為 pod 只有在出生那一刻會拿到數字。本來打算晚一點才把它們改成 `high`。

星期五，有人幫一個大客戶開了一組新的，沒有寫優先順序，所以拿到 `medium`。機器沒有空位，而 `medium` 贏過「沒有」。新的 ingester 就把正式在用的擠掉。被擠掉的會重新出生，這次它也是 `medium`，於是又去擠掉下一個。最後全部被擠光。

加開機器之後，位子夠了。接著換站在前面的 proxy 記憶體爆掉，流量是平常的十倍以上。Grafana 認為是客人的伺服器一直重送、送得太兇。前後總共 26 分鐘，資料一筆都沒掉。

## 怎麼救回來

1. `./oncall status`：客人連得到，但商店沒有回答，`kubectl` 正常。`kubectl get pods -A | grep store`：我們的只剩一個在跑，兩個 `Pending`，新客戶的兩個都在跑。
2. `kubectl -n shop get events | grep -i preempt` 會看到 `Preempted`，意思是「被擠掉」。我們的三個都被擠掉過，連現在在跑的那個也是。
3. 讓出位子。照 Grafana 的做法：

       docker start oncall-worker4 oncall-worker5

   或請新客戶先等：`kubectl -n big-customer scale deploy store --replicas=0`。
4. store 都回來了，商店又關門：`gate` 變成 `OOMKilled`，意思是記憶體用超過上限被停掉。合作店家正在把留著的訂單全部送過來。給它多一點記憶體：

       kubectl -n shop set resources deploy/gate --limits=memory=1Gi

   只給 512Mi，在比較快的電腦上不夠：兩個 gate 有一個一直死，等訂單送完才停。多開幾個 gate 也可以：`kubectl -n shop scale deploy gate --replicas=6`。
5. `./oncall done`。

## 怎麼讓它不再發生

把「誰重要」寫清楚，優先順序本來就是做這個用的：

    kubectl -n shop patch deployment store --patch-file cases/grafana-2019/answer/priority.yaml
    kubectl -n shop rollout status deployment store

新的 store 會一次擠掉一個舊的，客人不會發現。但也可能把大客戶的一個 store 擠掉大約一分鐘。之後用 `-n big-customer` 再做一次，兩邊就誰也擠不走誰。再打 `./oncall prove`：大客戶的 store 在旁邊等，我們的都還在。

改另一邊也可以：只要還有重要的東西沒寫優先順序，`medium` 就不該是預設值。

    kubectl patch priorityclass medium -p '{"globalDefault":false}'

第三種是讓 `medium` 只能排隊、不能擠人（`preemptionPolicy: Never`），也擋得住。這個欄位不能直接改，要把 class 刪掉重做。

代價是：第一種只保護 store，別的東西還是會被擠。第二種保護所有已經在跑的東西，但大家沒動手寫之前，優先順序等於沒有作用。第三種的 `medium` 連 `low` 都擠不掉了。

Grafana 的報告裡，前兩種都有提到，也說已經修好了。

PodDisruptionBudget（規定「至少要留幾個」）看起來很對，卻擋不住。它防的是 `kubectl drain` 這種有計畫的搬家。K8s 要擠掉 pod 的時候會盡量照它的規定，但沒有別的辦法時還是會擠。

## 這樣還沒解決的事

- 大客戶還是沒有位子。應該先買機器再開店，但這裡沒有任何東西會提早提醒你。
- 下次再有一大堆訂單湧進來，gate 還是會倒，除非你把多給的記憶體留著。還有哪些事故也會讓訂單堆起來？
- 現在是「沒寫的」一律輸給「有寫的」。下一個忘記寫的團隊，會遇到一樣的事。
