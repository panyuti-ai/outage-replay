## 提示 1
`kubectl get nodes` 和 `kubectl get pods -A` 看起來全部正常。所以換個問題：這台機器還連得到別台機器上的 pod 嗎？
`kubectl -n shop get pods -o wide` 看商店住在哪台、IP 是多少。用 `node oncall-worker` 登入機器，打 `curl -m 2 http://<web 的 IP>:8080`；再登入那個 pod 自己住的機器，打一樣的指令。

## 提示 2
pod 在自己那台機器上有回應，從別台就沒有。每台機器都需要一張「別台的 pod 要往哪走」的路標（route，路由）。在機器上打 `ip route` 可以看到路標，現在一張都沒有。
路標是 Calico（負責 K8s 網路的程式）貼的，它用 BGP（網路公司之間交換路線的方法）把路標傳給每台機器。那它應該跟誰拿？`kubectl get bgppeers -o yaml`

## 提示 3
`peerSelector` 寫著誰負責發路標：身上有某個標籤（label）的機器。`kubectl get nodes --show-labels` 會看到，現在沒有任何一台有那個標籤。
K8s 1.24 把那個標籤改名了。升級時舊的被拿掉，而網路剛好靠它。

## 提示 4
你想改東西，`kubectl` 卻等了十秒，然後說 `failed calling webhook "policy.shop.example"`。
API server（K8s 的服務台）每次改東西前，都要先問一支安檢程式。那支程式是另一台機器上的 pod，API server 現在也連不到它。所以變成：因為壞了，所以不能修。
只有安檢自己的設定不用過安檢：`kubectl get validatingwebhookconfiguration`

## 提示 5
先關掉安檢，再修網路，最後把安檢開回來。順序就是這樣。
接著是後半場：下次升級，標籤又會被拿掉。網路可以改靠哪一個標籤，是升級不會去動的？
