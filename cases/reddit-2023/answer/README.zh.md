# 發生了什麼事，還有一種解法

自己試過再看。Reddit 自己寫的報告：https://www.reddit.com/r/RedditEng/comments/11xx5o0/you_broke_reddit_the_piday_outage/

## 發生了什麼事

好幾年前，有個團隊把 pod 的網路設定成「由幾台機器把路線發給所有人」（Calico 的 route reflector）。他們用標籤 `node-role.kubernetes.io/master` 來挑那幾台，而且沒有寫下來。K8s 1.24 不再用這個標籤，[升級時會把它從舊機器上拿掉](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.24.md)。於是一台都挑不到，路線全部消失，不同機器上的 pod 再也連不到彼此。

它看起來卻像別的問題。改任何東西都會逾時，因為 API server 每次改東西前都要先問一支安檢程式（webhook），而它也連不到那個 pod。Reddit 把安檢拿掉，網站還是倒的。K8s 沒有辦法降版，所以他們從備份還原整個叢集，用的是一份從來沒在正式環境跑過的步驟。總共 314 分鐘。標籤這個原因，是事後才找到的。

## 怎麼救回來

1. `./oncall status`：客人找不到商店的地址，`kubectl` 有回應，而且什麼都是綠的。
2. web 的 pod 只有在自己那台有回應。在 worker 上打 `ip route`，沒有任何一行是通往別台 pod 的。
3. `kubectl get bgppeers -o yaml` 要找有 `node-role.kubernetes.io/master` 的機器。`kubectl get nodes --show-labels` 裡一台都沒有。
4. 改任何東西都會等十秒然後失敗，所以先處理安檢：

       kubectl delete validatingwebhookconfiguration policy
       kubectl label node oncall-control-plane node-role.kubernetes.io/master=

5. 幾秒內客人就回來了。把安檢裝回去：`kubectl apply -f cases/reddit-2023/policy.yaml`，再打 `./oncall done`。

## 怎麼讓它不再發生

`node-role.kubernetes.io/...` 是 K8s 的標籤，K8s 想拿掉就會拿掉。改用你自己的標籤：

    kubectl label node oncall-control-plane route-reflector=
    kubectl apply -f cases/reddit-2023/answer/network.yaml

再打 `./oncall prove`。標籤又被拿掉一次，沒有客人發現。

把 selector 改成 `node-role.kubernetes.io/control-plane` 也會過。打的字比較少，但一樣是押在別人管的標籤上。

讓每台機器都直接跟每台講（`nodeToNodeMeshEnabled: true`）看起來完全不用標籤，但擋不住。被標成「負責發路線」的機器，Calico 不會讓它加入這種互相講的方式，而 DNS 剛好住在那台。worker 之間又通了，客人還是查不到商店的地址。

## 這樣還沒解決的事

- 安檢問不到人的時候還是一律說不。平常這樣比較安全，但像今天這種日子，它會把你鎖在門外。Reddit 後來把大部分的安檢改成「問不到就放行」。換成你會改嗎？把理由寫進報告。
- 這裡只有一台在發路線，它倒了大家一起倒。真的叢集會放好幾台。
- 沒有任何東西告訴過你「網路靠一個標籤活著」。升級前先在所有設定裡搜尋 `node-role.kubernetes.io/master`，就會找到。
